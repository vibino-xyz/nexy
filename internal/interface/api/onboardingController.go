package api

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/vibino-xyz/commons/jwtauth"
	"github.com/vibino-xyz/commons/whttp"
	"github.com/vibino-xyz/nexy/internal/usecase/auth"
)

type OnboardingController struct {
	service  *auth.Service
	verifier *jwtauth.Verifier
}

func NewOnboardingController(service *auth.Service, verifier *jwtauth.Verifier) whttp.Controller {
	return &OnboardingController{service: service, verifier: verifier}
}

func (c *OnboardingController) Register(e *echo.Echo) {
	g := e.Group("/onboarding", jwtauth.Middleware(c.verifier))
	g.POST("/organization", c.handleCreateOrganization)
	g.POST("/invitations", c.handleInvite)
}

func (c *OnboardingController) handleCreateOrganization(ctx *echo.Context) error {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	var req createOrganizationRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if strings.TrimSpace(req.Name) == "" {
		return badRequest("name is required")
	}
	if strings.TrimSpace(req.Slug) == "" {
		return badRequest("slug is required")
	}

	org, result, err := c.service.CreateOrganization(
		ctx.Request().Context(), claims.UserId, req.Name, req.Slug, req.Description, requestMeta(ctx),
	)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusCreated, createOrganizationResponse{
		Organization: org,
		Tokens:       result.Tokens,
	})
}

func (c *OnboardingController) handleInvite(ctx *echo.Context) error {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	if claims.OrganizationId == "" {
		return badRequest("no active organization; create one first")
	}

	var req inviteRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}
	if len(req.Invitations) == 0 {
		return badRequest("at least one invitation is required")
	}

	invitations, err := c.service.InviteMembers(ctx.Request().Context(), claims.UserId, claims.OrganizationId, req.Invitations)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusCreated, invitationsResponse{Invitations: invitations})
}
