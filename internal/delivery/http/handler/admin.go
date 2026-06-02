package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/zhak0nty/gocloud/internal/domain"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

type AdminHandler struct{ audit domain.AuditRepository }

func NewAdminHandler(audit domain.AuditRepository) *AdminHandler {
	return &AdminHandler{audit: audit}
}

func (h *AdminHandler) ListAudit(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	events, total, err := h.audit.List(c.Context(), domain.AuditFilter{
		UserID:   c.Query("user_id"),
		Action:   domain.AuditAction(c.Query("action")),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return apierr.Respond(c, apierr.ErrInternal)
	}

	return c.JSON(fiber.Map{
		"total":  total,
		"page":   page,
		"events": events,
	})
}
