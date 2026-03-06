package messaging

import "context"

// Sender is the port for outbound WhatsApp messaging.
// Implementations: MockSender (Phase 1), CloudAPISender (Phase 2).
type Sender interface {
	SendWelcome(ctx context.Context, toPhone, companyName string) error
}
