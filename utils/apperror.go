package utils

import (
	"errors"
	"net/http"
)

// Kode error domain sesuai api/openapi.yaml (26 kode), ditambah 3 kode infrastruktur.
const (
	CodeValidationFailed        = "VALIDATION_FAILED"
	CodeUnauthenticated         = "UNAUTHENTICATED"
	CodeForbidden               = "FORBIDDEN"
	CodeNotFound                = "NOT_FOUND"
	CodeRateLimited             = "RATE_LIMITED"
	CodeAccountLocked           = "ACCOUNT_LOCKED"
	CodeIdempotencyConflict     = "IDEMPOTENCY_CONFLICT"
	CodeMemberInactive          = "MEMBER_INACTIVE"
	CodeMemberExpired           = "MEMBER_EXPIRED"
	CodeMemberHasOverdue        = "MEMBER_HAS_OVERDUE"
	CodeMemberHasFines          = "MEMBER_HAS_FINES"
	CodeLoanLimitReached        = "LOAN_LIMIT_REACHED"
	CodeCopyNotAvailable        = "COPY_NOT_AVAILABLE"
	CodeCopyOnHold              = "COPY_ON_HOLD"
	CodeNoActiveLoan            = "NO_ACTIVE_LOAN"
	CodeInvalidStateTransition  = "INVALID_STATE_TRANSITION"
	CodeRenewalNotAllowed       = "RENEWAL_NOT_ALLOWED"
	CodeReservationNotAllowed   = "RESERVATION_NOT_ALLOWED"
	CodeReservationLimit        = "RESERVATION_LIMIT"
	CodeDuplicateIdentity       = "DUPLICATE_IDENTITY"
	CodeDuplicateISBN           = "DUPLICATE_ISBN"
	CodeDuplicateResource       = "DUPLICATE_RESOURCE"
	CodeGuardianConsentRequired = "GUARDIAN_CONSENT_REQUIRED"
	CodeApprovalOrderViolation  = "APPROVAL_ORDER_VIOLATION"
	CodeInvalidRequestState     = "INVALID_REQUEST_STATE"
	CodeFineOverpayment         = "FINE_OVERPAYMENT"

	CodeInternalError      = "INTERNAL_ERROR"
	CodeMethodNotAllowed   = "METHOD_NOT_ALLOWED"
	CodeServiceUnavailable = "SERVICE_UNAVAILABLE"
)

// DomainCodes dipakai tes agar daftar kode tidak melenceng dari OpenAPI.
var DomainCodes = []string{
	CodeValidationFailed, CodeUnauthenticated, CodeForbidden, CodeNotFound, CodeRateLimited, CodeAccountLocked,
	CodeIdempotencyConflict, CodeMemberInactive, CodeMemberExpired, CodeMemberHasOverdue, CodeMemberHasFines,
	CodeLoanLimitReached, CodeCopyNotAvailable, CodeCopyOnHold, CodeNoActiveLoan, CodeInvalidStateTransition,
	CodeRenewalNotAllowed, CodeReservationNotAllowed, CodeReservationLimit, CodeDuplicateIdentity, CodeDuplicateISBN,
	CodeDuplicateResource, CodeGuardianConsentRequired, CodeApprovalOrderViolation, CodeInvalidRequestState,
	CodeFineOverpayment,
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// AppError adalah error bisnis yang dikembalikan service dan diterjemahkan handler menjadi respons.
type AppError struct {
	Status  int
	Code    string
	Message string
	Fields  []FieldError
	Data    any // opsional, mis. locked_until
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }

func NewAppError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

// ErrValidation membuat error 422 dengan daftar kolom bermasalah.
func ErrValidation(message string, fields ...FieldError) *AppError {
	e := NewAppError(http.StatusUnprocessableEntity, CodeValidationFailed, message)
	e.Fields = fields
	return e
}

// AsAppError mengambil *AppError dari rantai error.
func AsAppError(err error) (*AppError, bool) {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}
