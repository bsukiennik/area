package webhooks

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
	"main.go/contracts"
)

// WorkflowMatcher is the port through which the worker asks the workflows
// module which reactions should run for a normalized event.
type WorkflowMatcher func(ctx context.Context, db *gorm.DB, service string, ownerID int64, event contracts.Event) ([]contracts.Match, error)

// ReactionRegistry dispatches a catalog reaction name to its handler. An
// unknown name is skipped rather than guessed.
type ReactionRegistry map[string]contracts.ReactionHandler

func (r ReactionRegistry) Execute(ctx context.Context, name string, rc contracts.ReactionContext) error {
	if r == nil {
		return nil
	}
	handler, ok := r[name]
	if !ok {
		return nil
	}
	return handler.Execute(ctx, rc)
}

// Worker consumes verified deliveries in the background and dispatches the
// reactions selected by the workflows module.
type Worker struct {
	DB          *gorm.DB
	dispatcher  *ChannelDispatcher
	connections contracts.ConnectionProvider
	matcher     WorkflowMatcher
	reactions   ReactionRegistry
}

func NewWorker(db *gorm.DB, connections contracts.ConnectionProvider, matcher WorkflowMatcher, reactions ReactionRegistry) *Worker {
	return &Worker{
		DB:          db,
		dispatcher:  NewChannelDispatcher(256, 24*time.Hour),
		connections: connections,
		matcher:     matcher,
		reactions:   reactions,
	}
}

// Dispatcher is the receiver-side entry point for verified deliveries.
func (w *Worker) Dispatcher() Dispatcher { return w.dispatcher }

// Start blocks until the context is cancelled.
func (w *Worker) Start(ctx context.Context) {
	w.dispatcher.Run(ctx, w.handle)
}

func (w *Worker) handle(ctx context.Context, event contracts.Event) {
	subscriptions, err := subscriptionsForEvent(ctx, w.DB, event)
	if err != nil {
		log.Printf("%s delivery %s: subscription lookup failed", event.Service, event.DeliveryID)
		return
	}

	seenWorkflows := make(map[int64]bool)
	matched := 0

	for _, subscription := range subscriptions {
		connection, err := w.connections.GetByID(ctx, w.DB, subscription.ServiceConnectionID, event.Service)
		if err != nil {
			continue
		}
		token, err := w.connections.ValidToken(connection)
		if err != nil {
			continue
		}
		if w.matcher == nil {
			continue
		}

		matches, err := w.matcher(ctx, w.DB, event.Service, int64(connection.UserID), event)
		if err != nil {
			log.Printf("%s delivery %s: workflow matching failed", event.Service, event.DeliveryID)
			return
		}

		for _, match := range matches {
			if seenWorkflows[match.WorkflowID] {
				continue
			}
			seenWorkflows[match.WorkflowID] = true
			matched++

			rc := contracts.ReactionContext{
				Event:      event,
				WorkflowID: match.WorkflowID,
				Token:      token,
				Attributes: event.Attributes,
			}
			if err := w.reactions.Execute(ctx, match.ReactionName, rc); err != nil {
				log.Printf("%s delivery %s: reaction failed for workflow %d, %s",
					event.Service, event.DeliveryID, match.WorkflowID, err.Error())
			}
		}
	}

	log.Printf("%s delivery %s: %s on %s matched %d workflow(s)",
		event.Service, event.DeliveryID, event.Type, event.ResourceName, matched)
}
