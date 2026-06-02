package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/zhak0nty/gocloud/internal/delivery/http/middleware"
	"github.com/zhak0nty/gocloud/internal/usecase/auth"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

type AuthHandler struct{ uc *auth.UseCase }

func NewAuthHandler(uc *auth.UseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

type registerReq struct {
	Email       string `json:"email"       validate:"required,email"`
	Password    string `json:"password"    validate:"required,min=8"`
	DisplayName string `json:"display_name" validate:"required,min=2"`
}

type loginReq struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type logoutReq struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req registerReq
	if err := parseAndValidate(c, &req); err != nil {
		return apierr.Respond(c, err)
	}

	result, err := h.uc.Register(c.Context(), auth.RegisterInput{
		Email: req.Email, Password: req.Password, DisplayName: req.DisplayName,
	}, c.IP(), c.Get("User-Agent"))
	if err != nil {
		return apierr.Respond(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(authResponse(result))
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginReq
	if err := parseAndValidate(c, &req); err != nil {
		return apierr.Respond(c, err)
	}

	result, err := h.uc.Login(c.Context(), auth.LoginInput{
		Email: req.Email, Password: req.Password,
	}, c.IP(), c.Get("User-Agent"))
	if err != nil {
		return apierr.Respond(c, err)
	}

	return c.JSON(authResponse(result))
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req refreshReq
	if err := parseAndValidate(c, &req); err != nil {
		return apierr.Respond(c, err)
	}

	result, err := h.uc.Refresh(c.Context(), req.RefreshToken)
	if err != nil {
		return apierr.Respond(c, err)
	}

	return c.JSON(authResponse(result))
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req logoutReq
	if err := parseAndValidate(c, &req); err != nil {
		return apierr.Respond(c, err)
	}

	refreshClaims, _ := parseRefreshClaims(req.RefreshToken)
	refreshJTI := ""
	if refreshClaims != nil {
		refreshJTI = refreshClaims.JTI
	}

	_ = h.uc.Logout(c.Context(), middleware.JTI(c), refreshJTI, middleware.UserID(c))
	return c.JSON(fiber.Map{"message": "logged out"})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	user, err := h.uc.Me(c.Context(), middleware.UserID(c))
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(userResponse(user))
}

func authResponse(r *auth.AuthResult) fiber.Map {
	return fiber.Map{
		"access_token":  r.AccessToken,
		"refresh_token": r.RefreshToken,
		"expires_at":    r.AccessExp,
		"user":          userResponse(r.User),
	}
}
