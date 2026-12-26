// Package contracts holds the small, service-agnostic types shared by the
// webhooks core, the workflow module and reaction implementations. Nothing in
// this package knows GitHub, Discord or any other external service.
package contracts

import (
	"context"
	"errors"
	"net/http"
	"time"

	"gorm.io/gorm"
)

var (
	ErrInvalidSignature   = errors.New("invalid signature")
	ErrInvalidPayload     = errors.New("invalid payload")
	ErrConnectionNotFound = errors.New("external connection not found")
	ErrTokenMissing       = errors.New("access token is missing")
	ErrTokenExpired       = errors.New("access token has expired")
)

// Common attribute keys used by adapters and workflow/reaction modules.
const (
	AttrPullRequestNumber = "pull_request_number"
	AttrBaseRef           = "base_ref"
	AttrAuthorID          = "author_id"
	AttrAuthorName        = "author_name"
	AttrGuildID           = "guild_id"
	AttrGuildName         = "guild_name"
	AttrMessageContent    = "message_content"
)

// Event is a verified delivery normalized to a common shape. Service-specific
// details stay in Attributes so the core never parses a provider payload.
type Event struct {
	Service      string         `json:"service"`
	Type         string         `json:"type"`
	DeliveryID   string         `json:"delivery_id"`
	ResourceID   string         `json:"resource_id"`
	ResourceName string         `json:"resource_name"`
	Attributes   map[string]any `json:"attributes,omitempty"`
}

// Connection is the subset of a service connection needed to call an API.
type Connection struct {
	ID        uint
	UserID    uint
	Service   string
	Token     string
	ExpiresAt *time.Time
}

// CreateInput asks a service adapter to create a webhook. Target is the
// canonical resource name; Attributes carry service-specific fields such as
// owner and repository. The core reserves "connection_id" for the id of the
// authenticated connection; clients cannot set it. Adapters may use it to
// persist per-connection data such as a Discord webhook token.
type CreateInput struct {
	Target     string
	Events     []string
	Attributes map[string]any
}

// CreatedWebhook is the non-sensitive result of a creation call.
type CreatedWebhook struct {
	ID           string
	ResourceID   int64
	ResourceName string
	Events       []string
	Active       bool
}

// Match is a workflow selected by the workflows module. ReactionName is a
// catalog name resolved later through the reaction registry.
type Match struct {
	WorkflowID   int64
	ReactionName string
}

// ReactionContext is the data a reaction needs to run.
type ReactionContext struct {
	Event      Event
	WorkflowID int64
	Token      string
	Attributes map[string]any
}

// ErrorKind is the normalized failure of a service creation call.
type ErrorKind int

const (
	KindBadRequest ErrorKind = iota
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindUnavailable
)

// CreatorError carries a safe message and an HTTP-independent error kind.
type CreatorError struct {
	Kind    ErrorKind
	Message string
}

func (e *CreatorError) Error() string { return e.Message }

// Receiver verifies an incoming delivery and normalizes it into an Event.
type Receiver interface {
	Service() string
	Verify(body []byte, headers http.Header) (Event, error)
	Supports(event Event) bool
}

// Resource identifies the target a webhook will be attached to.
type Resource struct {
	ID   int64
	Name string
}

// Creator creates a webhook through an external service API. Resolve is
// separate from Create so the core can check for duplicates before creating
// anything remotely.
type Creator interface {
	Service() string
	Validate(input CreateInput) error
	Resolve(ctx context.Context, token string, input CreateInput) (Resource, error)
	Create(ctx context.Context, token string, input CreateInput, resource Resource) (CreatedWebhook, error)
}

// ConnectionProvider looks up connections and validates tokens without the
// core knowing anything about the storage model.
type ConnectionProvider interface {
	Get(ctx context.Context, db *gorm.DB, userID uint, service string) (*Connection, error)
	GetByID(ctx context.Context, db *gorm.DB, connectionID uint, service string) (*Connection, error)
	ValidToken(connection *Connection) (string, error)
}

// ReactionHandler runs a catalog reaction.
type ReactionHandler interface {
	Name() string
	Execute(ctx context.Context, rc ReactionContext) error
}
