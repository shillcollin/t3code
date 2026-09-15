package provider

import (
	"context"
	"fmt"
	"time"
)

// Provider handles interactions with LLMs
type Provider struct {
}

func NewProvider() *Provider {
	return &Provider{}
}

// GenerateResponse is a mock implementation of a language model generation
// In reality this would invoke Claude, Codex, etc.
func (p *Provider) GenerateResponse(ctx context.Context, input string) (string, error) {
	// Simulate some delay
	select {
	case <-time.After(1 * time.Second):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	return fmt.Sprintf("I received your message: %q\nThis is a mock response from the Go port of T3 Code.", input), nil
}
