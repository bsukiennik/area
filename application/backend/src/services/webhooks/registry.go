package webhooks

import (
	"strings"

	"main.go/contracts"
)

// Registry maps service names to their adapters. Adding a new service only
// requires registering adapters here; the core never changes. Names are
// matched case-insensitively so routes can use lowercase paths.
type Registry struct {
	receivers map[string]contracts.Receiver
	creators  map[string]contracts.Creator
}

func NewRegistry() *Registry {
	return &Registry{
		receivers: make(map[string]contracts.Receiver),
		creators:  make(map[string]contracts.Creator),
	}
}

func (r *Registry) Register(receiver contracts.Receiver, creator contracts.Creator) {
	if receiver != nil {
		r.receivers[normalizeService(receiver.Service())] = receiver
	}
	if creator != nil {
		r.creators[normalizeService(creator.Service())] = creator
	}
}

func (r *Registry) Receiver(service string) contracts.Receiver {
	return r.receivers[normalizeService(service)]
}

func (r *Registry) Creator(service string) contracts.Creator {
	return r.creators[normalizeService(service)]
}

func normalizeService(service string) string {
	return strings.ToLower(strings.TrimSpace(service))
}
