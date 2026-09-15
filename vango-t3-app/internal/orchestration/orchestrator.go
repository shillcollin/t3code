package orchestration

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/pingdotgg/t3code-vango/internal/db"
	"github.com/pingdotgg/t3code-vango/internal/domain"
	"github.com/pingdotgg/t3code-vango/internal/provider"
)

type EventBus struct {
	mu        sync.RWMutex
	listeners map[int]func(domain.OrchestrationEvent)
	nextId    int
}

func NewEventBus() *EventBus {
	return &EventBus{
		listeners: make(map[int]func(domain.OrchestrationEvent)),
	}
}

func (b *EventBus) Subscribe(fn func(domain.OrchestrationEvent)) func() {
	b.mu.Lock()
	id := b.nextId
	b.nextId++
	b.listeners[id] = fn
	b.mu.Unlock()

	return func() {
		b.mu.Lock()
		delete(b.listeners, id)
		b.mu.Unlock()
	}
}

type EventStream struct {
	bus *EventBus
}

func (e *EventStream) Subscribe(fn func(domain.OrchestrationEvent)) func() {
	return e.bus.Subscribe(fn)
}

func (o *Orchestrator) SubscribeEvents() *EventStream {
	return &EventStream{bus: o.EventBus}
}

func (b *EventBus) Publish(evt domain.OrchestrationEvent) {
	b.mu.RLock()
	var fns []func(domain.OrchestrationEvent)
	for _, fn := range b.listeners {
		fns = append(fns, fn)
	}
	b.mu.RUnlock()

	for _, fn := range fns {
		// execute synchronously for simplicity in this port
		fn(evt)
	}
}

type Orchestrator struct {
	EventBus *EventBus
	Store    *db.Store
	Provider *provider.Provider
}

var SharedOrchestrator *Orchestrator
var initOnce sync.Once
var initErr error

func GetSharedOrchestrator() (*Orchestrator, error) {
	initOnce.Do(func() {
		store, err := db.GetSharedStore()
		if err != nil {
			initErr = err
			return
		}
		SharedOrchestrator = &Orchestrator{
			EventBus: NewEventBus(),
			Store:    store,
			Provider: provider.NewProvider(),
		}
	})
	return SharedOrchestrator, initErr
}

func (o *Orchestrator) DispatchCommand(ctx context.Context, cmd interface{}) error {
	switch c := cmd.(type) {
	case domain.ClientThreadTurnStartCommand:
		slog.Info("Handling thread.turn.start", "threadId", c.ThreadId, "message", c.Message.Text)

		// Create message
		msg := domain.OrchestrationMessage{
			ID:        c.Message.MessageId,
			Role:      domain.OrchestrationMessageRole(c.Message.Role),
			Text:      c.Message.Text,
			Streaming: false,
		}

		err := o.Store.CreateMessage(msg, c.ThreadId)
		if err != nil {
			return fmt.Errorf("failed to save message: %w", err)
		}

		// Emit event so UI updates
		evt := domain.OrchestrationEvent{
			Type:     domain.EventTypeThreadMessageSent,
			EventId:  domain.EventId(GenerateId("evt_")),
			ThreadId: c.ThreadId,
			Message:  &msg,
			Metadata: domain.OrchestrationEventMetadata{
				Timestamp: time.Now().UTC(),
			},
		}
		o.EventBus.Publish(evt)

		// Async provider execution
		go func() {
			// Create background context or use request context if desired. Let's use background for now so it doesn't cancel when the websocket/action finishes
			responseCtx := context.Background()

			responseText, genErr := o.Provider.GenerateResponse(responseCtx, msg.Text)
			if genErr != nil {
				slog.Error("Provider generation failed", "error", genErr)
				responseText = fmt.Sprintf("Error generating response: %v", genErr)
			}

			responseMsg := domain.OrchestrationMessage{
				ID:        domain.MessageId(GenerateId("msg_")),
				Role:      "assistant",
				Text:      responseText,
				Streaming: false,
			}

			if err := o.Store.CreateMessage(responseMsg, c.ThreadId); err != nil {
				slog.Error("Failed to save assistant message", "error", err)
				return
			}

			responseEvt := domain.OrchestrationEvent{
				Type:     domain.EventTypeThreadMessageSent,
				EventId:  domain.EventId(GenerateId("evt_")),
				ThreadId: c.ThreadId,
				Message:  &responseMsg,
				Metadata: domain.OrchestrationEventMetadata{
					Timestamp: time.Now().UTC(),
				},
			}
			o.EventBus.Publish(responseEvt)
		}()

		return nil
	default:
		slog.Warn("Unknown command type dispatched", "type", fmt.Sprintf("%T", cmd))
		return nil
	}
}

func GenerateId(prefix string) string {
	b := make([]byte, 8)
	rand.Read(b)
	return prefix + hex.EncodeToString(b)
}
