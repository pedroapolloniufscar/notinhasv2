package domain

import "errors"

var (
	ErrEmailAlreadyInUse    = errors.New("email already in use")
	ErrPhoneAlreadyInUse    = errors.New("whatsapp phone already in use")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrLastAdminProtection  = errors.New("cannot remove or deactivate the last active admin")
	ErrNotFound             = errors.New("not found")
	ErrWeakPassword         = errors.New("password must be at least 8 characters and contain at least one letter and one number")
	ErrTermsNotAccepted     = errors.New("terms of use and privacy policy must be accepted")
	ErrInvalidCNPJ          = errors.New("invalid CNPJ format")
	ErrInvalidPhone         = errors.New("invalid WhatsApp phone format (use E.164, e.g. +5511999999999)")
	ErrAccountInactive      = errors.New("account is inactive")
)
