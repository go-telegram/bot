package bot

import (
	"errors"
	"fmt"
)

var (
	ErrorForbidden               = errors.New("forbidden")
	ErrorBadRequest              = errors.New("bad request")
	ErrorUnauthorized            = errors.New("unauthorized")
	ErrorTooManyRequests         = errors.New("too many requests")
	ErrorNotFound                = errors.New("not found")
	ErrorConflict                = errors.New("conflict")
	ErrorWebhookReplyUnavailable = errors.New("webhook reply unavailable")
	ErrorWebAppInitDataMalformed = errors.New("malformed web app data")
	ErrorWebAppInitDataUnsigned  = errors.New("web app data has no hash or signature")
	ErrorWebAppInitDataInvalid   = errors.New("invalid web app data hash or signature")
	ErrorWebAppInitDataExpired   = errors.New("web app data expired")
)

type TooManyRequestsError struct {
	Message    string
	RetryAfter int
}

func (e *TooManyRequestsError) Error() string {
	return fmt.Sprintf("%s: retry_after %d", e.Message, e.RetryAfter)
}

// Is reports whether target is ErrorTooManyRequests, so errors.Is works
// the same way it does for the other API errors.
func (e *TooManyRequestsError) Is(target error) bool {
	return target == ErrorTooManyRequests
}

func IsTooManyRequestsError(err error) bool {
	var tooManyRequestsErr *TooManyRequestsError
	return errors.As(err, &tooManyRequestsErr)
}

type MigrateError struct {
	Message         string
	MigrateToChatID int
}

func (e *MigrateError) Error() string {
	return fmt.Sprintf("%s: migrate_to_chat_id %d", e.Message, e.MigrateToChatID)
}

// Is reports whether target is ErrorBadRequest, which is how Telegram
// reports a chat migration.
func (e *MigrateError) Is(target error) bool {
	return target == ErrorBadRequest
}

func IsMigrateError(err error) bool {
	var migrateErr *MigrateError
	return errors.As(err, &migrateErr)
}
