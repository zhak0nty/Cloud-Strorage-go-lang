package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/zhak0nty/gocloud/internal/infrastructure/redis"
	"github.com/zhak0nty/gocloud/pkg/apierr"
	pkgjwt "github.com/zhak0nty/gocloud/pkg/jwt"
)

const (
	CtxUserID = "user_id"
	CtxEmail  = "user_email"
	CtxRole   = "user_role"
	CtxJTI    = "jti"
)

func JWTAuth(jwtMgr *pkgjwt.Manager, tokens *redis.TokenStore) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return apierr.Respond(c, apierr.ErrUnauthorized)
		}
		raw := strings.TrimPrefix(header, "Bearer ")

		claims, err := jwtMgr.ParseAccess(raw)
		if err != nil {
			return apierr.Respond(c, apierr.ErrTokenInvalid)
		}

		blacklisted, err := tokens.IsAccessTokenBlacklisted(c.Context(), claims.JTI)
		if err != nil || blacklisted {
			return apierr.Respond(c, apierr.ErrTokenInvalid)
		}

		c.Locals(CtxUserID, claims.UserID)
		c.Locals(CtxEmail, claims.Email)
		c.Locals(CtxRole, claims.Role)
		c.Locals(CtxJTI, claims.JTI)
		return c.Next()
	}
}

func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Locals(CtxRole) != "admin" {
			return apierr.Respond(c, apierr.ErrForbidden)
		}
		return c.Next()
	}
}

func UserID(c *fiber.Ctx) string {
	v, _ := c.Locals(CtxUserID).(string)
	return v
}

func JTI(c *fiber.Ctx) string {
	v, _ := c.Locals(CtxJTI).(string)
	return v
}
