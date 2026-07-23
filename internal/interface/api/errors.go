package api

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/vibino-xyz/nexy/internal/usecase/auth"
)

// httpError maps a usecase error to an echo HTTPError with a safe status code.
// Unknown errors become 500 with a generic message so internals never leak.
func httpError(err error) error {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials), errors.Is(err, auth.ErrInvalidToken):
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	case errors.Is(err, auth.ErrUserNotFound),
		errors.Is(err, auth.ErrOrgNotFound),
		errors.Is(err, auth.ErrMemberNotFound),
		errors.Is(err, auth.ErrInvitationNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, auth.ErrForbidden),
		errors.Is(err, auth.ErrNotMember),
		errors.Is(err, auth.ErrCannotModifyOwner),
		errors.Is(err, auth.ErrCannotModifySelf):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	case errors.Is(err, auth.ErrUsernameTaken),
		errors.Is(err, auth.ErrSlugTaken),
		errors.Is(err, auth.ErrInvitationExists),
		errors.Is(err, auth.ErrAlreadyVerified),
		errors.Is(err, auth.ErrPasswordAlreadySet):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, auth.ErrInvalidOTP),
		errors.Is(err, auth.ErrEmailNotVerified),
		errors.Is(err, auth.ErrPasswordNotSet),
		errors.Is(err, auth.ErrSystemRoleMissing),
		errors.Is(err, auth.ErrInvalidRole):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}

// badRequest is a helper for request-validation failures.
func badRequest(message string) error {
	return echo.NewHTTPError(http.StatusBadRequest, message)
}
