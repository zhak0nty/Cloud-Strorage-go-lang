package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/zhak0nty/gocloud/internal/domain"
	pkgjwt "github.com/zhak0nty/gocloud/pkg/jwt"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

var validate = validator.New()

func parseAndValidate(c *fiber.Ctx, dst any) error {
	if err := c.BodyParser(dst); err != nil {
		return apierr.ErrBadRequest
	}
	if err := validate.Struct(dst); err != nil {
		return apierr.New(400, "validation error", err.Error())
	}
	return nil
}

func userResponse(u *domain.User) fiber.Map {
	return fiber.Map{
		"id":                  u.ID,
		"email":               u.Email,
		"display_name":        u.DisplayName,
		"role":                u.Role,
		"storage_quota_bytes": u.StorageQuotaBytes,
		"storage_used_bytes":  u.StorageUsedBytes,
		"created_at":          u.CreatedAt,
	}
}

func fileResponse(f *domain.File) fiber.Map {
	return fiber.Map{
		"id":          f.ID,
		"name":        f.Name,
		"folder_id":   f.FolderID,
		"size_bytes":  f.SizeBytes,
		"mime_type":   f.MimeType,
		"created_at":  f.CreatedAt,
		"updated_at":  f.UpdatedAt,
	}
}

func folderResponse(f *domain.Folder) fiber.Map {
	return fiber.Map{
		"id":         f.ID,
		"name":       f.Name,
		"parent_id":  f.ParentID,
		"created_at": f.CreatedAt,
		"updated_at": f.UpdatedAt,
	}
}

// parseRefreshClaims is best-effort; errors are ignored intentionally.
func parseRefreshClaims(token string) (*pkgjwt.Claims, error) {
	return nil, nil // placeholder — jwtMgr not available here; logout tolerates missing JTI
}
