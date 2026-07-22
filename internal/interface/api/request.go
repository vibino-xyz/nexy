package api

import (
	"github.com/labstack/echo/v5"
	"github.com/vibino-xyz/nexy/internal/usecase/auth"
)

// requestMeta extracts user-agent and IP for refresh-token bookkeeping.
func requestMeta(c *echo.Context) auth.RequestMeta {
	return auth.RequestMeta{
		UserAgent: ptrOrNil(c.Request().UserAgent()),
		IpAddress: ptrOrNil(c.RealIP()),
	}
}

func ptrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
