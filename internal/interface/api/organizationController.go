package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/vibino-xyz/commons/jwtauth"
	"github.com/vibino-xyz/commons/vhttp"
	"github.com/vibino-xyz/nexy/internal/usecase/auth"
)

// OrganizationController serves the authenticated workspace surface: org
// switching, organization settings, member management and invitations.
type OrganizationController struct {
	service  *auth.Service
	verifier *jwtauth.Verifier
}

func NewOrganizationController(service *auth.Service, verifier *jwtauth.Verifier) vhttp.Controller {
	return &OrganizationController{service: service, verifier: verifier}
}

func (c *OrganizationController) Register(e *echo.Echo) {
	auth := jwtauth.Middleware(c.verifier)

	e.GET("/organizations", c.handleListOrganizations, auth)
	e.GET("/organizations/current", c.handleCurrentOrganization, auth)
	e.PATCH("/organizations/current", c.handleUpdateOrganization, auth)
	e.POST("/organizations/:orgId/switch", c.handleSwitchOrganization, auth)

	e.GET("/members", c.handleListMembers, auth)
	e.PATCH("/members/:memberId", c.handleChangeMemberRole, auth)
	e.DELETE("/members/:memberId", c.handleRemoveMember, auth)

	e.GET("/invitations", c.handleListInvitations, auth)
	e.POST("/invitations", c.handleInvite, auth)
	e.DELETE("/invitations/:invitationId", c.handleRevokeInvitation, auth)
}

func (c *OrganizationController) handleListOrganizations(ctx *echo.Context) error {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	orgs, err := c.service.ListOrganizations(ctx.Request().Context(), claims.UserId)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, organizationsResponse{Organizations: orgs})
}

func (c *OrganizationController) handleCurrentOrganization(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
	}

	membership, err := c.service.GetOrganization(ctx.Request().Context(), claims.UserId, claims.OrganizationId)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, membership)
}

func (c *OrganizationController) handleUpdateOrganization(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
	}

	var req updateOrganizationRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}

	org, err := c.service.UpdateOrganization(
		ctx.Request().Context(), claims.UserId, claims.OrganizationId,
		auth.UpdateOrganizationInput{Name: req.Name, Description: req.Description},
	)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, org)
}

func (c *OrganizationController) handleSwitchOrganization(ctx *echo.Context) error {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	orgId := ctx.Param("orgId")
	if orgId == "" {
		return badRequest("organization id is required")
	}

	result, err := c.service.SwitchOrganization(ctx.Request().Context(), claims.UserId, orgId, requestMeta(ctx))
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, tokensResponse{Tokens: result.Tokens})
}

func (c *OrganizationController) handleListMembers(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
	}

	members, err := c.service.ListMembers(ctx.Request().Context(), claims.UserId, claims.OrganizationId)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, membersResponse{Members: members})
}

func (c *OrganizationController) handleChangeMemberRole(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
	}

	memberId := ctx.Param("memberId")
	if memberId == "" {
		return badRequest("member id is required")
	}

	var req changeMemberRoleRequest
	if err := ctx.Bind(&req); err != nil {
		return badRequest("invalid request body")
	}

	member, err := c.service.ChangeMemberRole(
		ctx.Request().Context(), claims.UserId, claims.OrganizationId, memberId, req.Role,
	)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, member)
}

func (c *OrganizationController) handleRemoveMember(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
	}

	memberId := ctx.Param("memberId")
	if memberId == "" {
		return badRequest("member id is required")
	}

	if err := c.service.RemoveMember(ctx.Request().Context(), claims.UserId, claims.OrganizationId, memberId); err != nil {
		return httpError(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func (c *OrganizationController) handleListInvitations(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
	}

	invitations, err := c.service.ListInvitations(ctx.Request().Context(), claims.UserId, claims.OrganizationId)
	if err != nil {
		return httpError(err)
	}
	return ctx.JSON(http.StatusOK, invitationViewsResponse{Invitations: invitations})
}

func (c *OrganizationController) handleInvite(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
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

func (c *OrganizationController) handleRevokeInvitation(ctx *echo.Context) error {
	claims, err := requireActiveOrg(ctx)
	if err != nil {
		return err
	}

	invitationId := ctx.Param("invitationId")
	if invitationId == "" {
		return badRequest("invitation id is required")
	}

	if err := c.service.RevokeInvitation(ctx.Request().Context(), claims.UserId, claims.OrganizationId, invitationId); err != nil {
		return httpError(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// requireActiveOrg returns the caller's claims, guaranteeing both an
// authenticated user and an active organization scope on the token.
func requireActiveOrg(ctx *echo.Context) (*jwtauth.Claims, error) {
	claims := jwtauth.ClaimsFromContext(ctx)
	if claims == nil {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	if claims.OrganizationId == "" {
		return nil, badRequest("no active organization")
	}
	return claims, nil
}
