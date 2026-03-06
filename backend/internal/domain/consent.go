package domain

import (
	"time"

	"github.com/google/uuid"
)

type ConsentAction string

const (
	ActionAccept   ConsentAction = "accept"
	ActionWithdraw ConsentAction = "withdraw"
)

type Consent struct {
	ID            uuid.UUID     `db:"id"`
	UserID        uuid.UUID     `db:"user_id"`
	CompanyID     uuid.UUID     `db:"company_id"`
	TermsVersion  string        `db:"terms_version"`
	PolicyVersion string        `db:"policy_version"`
	ConsentedAt   time.Time     `db:"consented_at"`
	IPAddress     string        `db:"ip_address"`
	UserAgent     string        `db:"user_agent"`
	Action        ConsentAction `db:"action"`
}
