package api

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/vibino-xyz/commons/jwtauth"
	"github.com/vibino-xyz/commons/whttp"
	"github.com/vibino-xyz/nexy/internal/usecase/auth"
)

const minPasswordLength = 8

type AuthController struct {
	service  *auth.Service
	verifier *jwtauth.Verifier
}

func NewAuthController(service *auth.Service, verifier *jwtauth.Verifier) whttp.Controller {
	return &AuthController{service: service, verifier: verifier}
}

func (c *AuthController) Register(e *echo.Echo) {
	e.POST("/auth/start", c.handleStart)
	e.POST("/auth/verify", c.handleVerify)
	e.POST("/auth/resend-otp", c.handleResend)
	e.POST("/auth/login", c.handleLogin)
	e.POST("/auth/refresh", c.handleRefresh)
	e.POST("/auth/logout", c.handleLogout)

	// Authenticated onboarding steps that operate on the current user.
	requireAuth := jwtauth.Middleware(c.verifier)
	e.POST("/auth/password", c.handleSetPassword, requireAuth)
	e.POST("/auth/profile", c.handleProfile, requireAuth)
	e.GET("/me", c.handleMe, requireAuth)
}

func (c *AuthController) handleStart(ctx *echo.Context) error {
	var req startRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if strings.TrimSpace(req.Email) == "" {
		return badRequest("email is required")
	}

	result, err := c.service.Start(ctx.Request().Context(), req.Email)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

func (c *AuthController) handleVerify(ctx *echo.Context) error {
	var req verifyRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Code) == "" {
		return badRequest("email and code are required")
	}

	result, err := c.service.VerifyEmail(ctx.Request().Context(), req.Email, req.Code, requestMeta(ctx))
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

func (c *AuthController) handleResend(ctx *echo.Context) error {
	var req resendRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if strings.TrimSpace(req.Email) == "" {
		return badRequest("email is required")
	}

	if err := c.service.ResendOTP(ctx.Request().Context(), req.Email); err != nil {
		return httpError(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func (c *AuthController) handleLogin(ctx *echo.Context) error {
	var req loginRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		return badRequest("email and password are required")
	}

	result, err := c.service.Login(ctx.Request().Context(), req.Email, req.Password, requestMeta(ctx))
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

func (c *AuthController) handleRefresh(ctx *echo.Context) error {
	var req refreshRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if req.RefreshToken == "" {
		return badRequest("refresh_token is required")
	}

	result, err := c.service.Refresh(ctx.Request().Context(), req.RefreshToken, requestMeta(ctx))
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

func (c *AuthController) handleLogout(ctx *echo.Context) error {
	var req logoutRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if req.RefreshToken == "" {
		return badRequest("refresh_token is required")
	}

	if err := c.service.Logout(ctx.Request().Context(), req.RefreshToken); err != nil {
		return httpError(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func (c *AuthController) handleSetPassword(ctx *echo.Context) error {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	var req setPasswordRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if len(req.Password) < minPasswordLength {
		return badRequest("password must be at least 8 characters")
	}

	u, err := c.service.SetPassword(ctx.Request().Context(), claims.UserId, req.Password)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, u)
}

func (c *AuthController) handleProfile(ctx *echo.Context) error {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	var req profileRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if strings.TrimSpace(req.FirstName) == "" {
		return badRequest("first_name is required")
	}

	u, err := c.service.CompleteProfile(ctx.Request().Context(), claims.UserId, req.FirstName, req.LastName, req.Username)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, u)
}

func (c *AuthController) handleMe(ctx *echo.Context) error {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	u, err := c.service.Me(ctx.Request().Context(), claims.UserId)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, u)
}
