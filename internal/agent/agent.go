package agent

import (
	"context"
	"simple-cost-agent/internal/guardrail"
	"simple-cost-agent/internal/session"
	"strings"
)

type SessionStore interface {
	Append(sessionID string, msg session.Message) error
	History(sessionID string) []session.Message
}

type LLMClient interface {
	Complete(ctx context.Context, messages []session.Message) (string, error)
}

type Agent struct {
	store SessionStore
	llm   LLMClient
}

func New(store SessionStore, llm LLMClient) *Agent {
	return &Agent{
		store: store,
		llm:   llm,
	}
}

func (a *Agent) Ask(ctx context.Context, sessionID, message string) (string, error) {
	// Validate session
	if strings.TrimSpace(sessionID) == "" {
		return "", session.ErrEmptySessionID
	}

	// Validate User Message
	if err := guardrail.ValidateUserMessage(message); err != nil {
		return "", err
	}

	// Load history
	history := a.store.History(sessionID)
	userMsg := session.Message{
		Role:    session.RoleUser,
		Content: message,
	}
	messages := append(history, userMsg)

	// Generate response
	reply, err := a.llm.Complete(ctx, messages)
	if err != nil {
		return "", err
	}

	replyMsg := session.Message{
		Role:    session.RoleAssistant,
		Content: reply,
	}

	// Persist response
	if err := a.store.Append(sessionID, userMsg); err != nil {
		return "", err
	}

	if err := a.store.Append(sessionID, replyMsg); err != nil {
		return "", err
	}

	return reply, nil
}
