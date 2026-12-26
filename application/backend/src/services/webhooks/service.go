package webhooks

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services"
)

// ServiceError carries the HTTP mapping of an expected use-case failure.
type ServiceError struct {
	Status      int
	Message     string
	Reauthorize bool
	Extras      map[string]any
}

func (e *ServiceError) Error() string { return e.Message }

// Service implements the create-webhook use case for any registered service.
type Service struct {
	DB          *gorm.DB
	Registry    *Registry
	Connections contracts.ConnectionProvider
}

func NewService(db *gorm.DB, registry *Registry, connections contracts.ConnectionProvider) *Service {
	return &Service{DB: db, Registry: registry, Connections: connections}
}

// Create validates the request through the service adapter, uses the user's
// stored connection and persists the resulting subscription.
func (s *Service) Create(ctx context.Context, serviceName string, userID uint, input contracts.CreateInput) (*createWebhookResponse, error) {
	creator := s.Registry.Creator(serviceName)
	if creator == nil {
		return nil, &ServiceError{Status: http.StatusNotFound, Message: "unsupported service: " + serviceName}
	}
	// Use the adapter's canonical name for connections, errors and logs.
	serviceName = creator.Service()
	active, err := services.ActiveByName(s.DB, serviceName)
	if err != nil || !active {
		return nil, &ServiceError{Status: http.StatusServiceUnavailable, Message: serviceName + " service is disabled"}
	}
	if err := creator.Validate(input); err != nil {
		return nil, &ServiceError{Status: http.StatusBadRequest, Message: err.Error()}
	}

	connection, err := s.Connections.Get(ctx, s.DB, userID, serviceName)
	if err != nil {
		return nil, connectionError(err, serviceName)
	}
	token, err := s.Connections.ValidToken(connection)
	if err != nil {
		return nil, connectionError(err, serviceName)
	}

	// Adapters that need to persist data alongside a webhook (for example a
	// Discord webhook token) can read the authenticated connection id from the
	// attributes. Clients cannot set it and it is never part of a response.
	scoped := withConnectionID(input, connection.ID)

	resource, err := creator.Resolve(ctx, token, scoped)
	if err != nil {
		return nil, creatorFailure(err)
	}

	existing, err := findSubscription(ctx, s.DB, connection.ID, resource.ID)
	if err != nil {
		return nil, &ServiceError{Status: http.StatusInternalServerError, Message: "could not check existing webhooks"}
	}
	if existing != nil {
		return nil, &ServiceError{
			Status:  http.StatusConflict,
			Message: "a webhook already exists for this repository",
			Extras:  map[string]any{"webhook_id": existing.WebhookID},
		}
	}

	created, err := creator.Create(ctx, token, scoped, resource)
	if err != nil {
		return nil, creatorFailure(err)
	}
	webhookID, err := strconv.ParseInt(created.ID, 10, 64)
	if err != nil || webhookID == 0 {
		return nil, &ServiceError{Status: http.StatusBadGateway, Message: "service returned an invalid webhook id"}
	}

	subscription := WebhookSubscription{
		ServiceConnectionID: connection.ID,
		RepositoryID:        created.ResourceID,
		RepositoryName:      created.ResourceName,
		WebhookID:           webhookID,
	}
	if err := s.DB.WithContext(ctx).Create(&subscription).Error; err != nil {
		if isDuplicateError(err) {
			return nil, &ServiceError{Status: http.StatusConflict, Message: "a webhook already exists for this repository"}
		}
		return nil, &ServiceError{Status: http.StatusInternalServerError, Message: "could not save webhook subscription"}
	}

	return &createWebhookResponse{
		ID:             subscription.ID,
		WebhookID:      webhookID,
		RepositoryID:   created.ResourceID,
		RepositoryName: created.ResourceName,
		Events:         created.Events,
		Active:         created.Active,
		CreatedAt:      subscription.CreatedAt,
	}, nil
}

// withConnectionID copies the adapter input and adds the reserved
// connection_id attribute. Copying avoids mutating a caller's map.
func withConnectionID(input contracts.CreateInput, connectionID uint) contracts.CreateInput {
	attributes := make(map[string]any, len(input.Attributes)+1)
	for key, value := range input.Attributes {
		attributes[key] = value
	}
	attributes["connection_id"] = strconv.FormatUint(uint64(connectionID), 10)
	return contracts.CreateInput{
		Target:     input.Target,
		Events:     input.Events,
		Attributes: attributes,
	}
}

func connectionError(err error, serviceName string) *ServiceError {
	switch {
	case errors.Is(err, contracts.ErrConnectionNotFound):
		return &ServiceError{
			Status:  http.StatusNotFound,
			Message: "no " + serviceName + " connection found for this user",
		}
	case errors.Is(err, contracts.ErrTokenExpired), errors.Is(err, contracts.ErrTokenMissing):
		return &ServiceError{
			Status:      http.StatusUnauthorized,
			Message:     serviceName + " connection is no longer valid",
			Reauthorize: true,
		}
	default:
		return &ServiceError{Status: http.StatusInternalServerError, Message: "could not load service connection"}
	}
}

// creatorFailure maps adapter errors to service errors without exposing tokens.
func creatorFailure(err error) *ServiceError {
	var creatorErr *contracts.CreatorError
	if !errors.As(err, &creatorErr) {
		return &ServiceError{Status: http.StatusBadGateway, Message: "could not reach service"}
	}

	status := map[contracts.ErrorKind]int{
		contracts.KindBadRequest:   http.StatusBadRequest,
		contracts.KindUnauthorized: http.StatusUnauthorized,
		contracts.KindForbidden:    http.StatusForbidden,
		contracts.KindNotFound:     http.StatusNotFound,
		contracts.KindConflict:     http.StatusConflict,
		contracts.KindUnavailable:  http.StatusBadGateway,
	}[creatorErr.Kind]
	if status == 0 {
		status = http.StatusBadGateway
	}
	return &ServiceError{Status: status, Message: creatorErr.Message}
}
