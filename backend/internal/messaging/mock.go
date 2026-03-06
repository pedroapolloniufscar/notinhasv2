package messaging

import (
	"context"
	"log/slog"
)

// MockSender logs welcome messages without sending them.
// Used in Phase 1. Replace with CloudAPISender in Phase 2.
type MockSender struct {
	Logger *slog.Logger
}

func (m *MockSender) SendWelcome(ctx context.Context, toPhone, companyName string) error {
	logger := m.Logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.Info("whatsapp mock: send_welcome",
		"to", toPhone,
		"company", companyName,
	)
	return nil
}
