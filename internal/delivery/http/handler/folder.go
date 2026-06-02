package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/zhak0nty/gocloud/internal/delivery/http/middleware"
	folderuc "github.com/zhak0nty/gocloud/internal/usecase/folder"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

type FolderHandler struct{ uc *folderuc.UseCase }

func NewFolderHandler(uc *folderuc.UseCase) *FolderHandler {
	return &FolderHandler{uc: uc}
}

func (h *FolderHandler) ListContents(c *fiber.Ctx) error {
	ownerID := middleware.UserID(c)
	var folderID *string
	if id := c.Params("id"); id != "" && id != "root" {
		folderID = &id
	}

	contents, err := h.uc.ListContents(c.Context(), ownerID, folderID)
	if err != nil {
		return apierr.Respond(c, err)
	}

	folders := make([]fiber.Map, len(contents.Folders))
	for i, f := range contents.Folders {
		folders[i] = folderResponse(f)
	}
	files := make([]fiber.Map, len(contents.Files))
	for i, f := range contents.Files {
		files[i] = fileResponse(f)
	}

	resp := fiber.Map{"folders": folders, "files": files}
	if contents.Folder != nil {
		resp["folder"] = folderResponse(contents.Folder)
	}
	return c.JSON(resp)
}

func (h *FolderHandler) Create(c *fiber.Ctx) error {
	var req struct {
		Name     string  `json:"name"      validate:"required,min=1,max=255"`
		ParentID *string `json:"parent_id"`
	}
	if err := parseAndValidate(c, &req); err != nil {
		return apierr.Respond(c, err)
	}

	f, err := h.uc.Create(c.Context(), folderuc.CreateInput{
		OwnerID:  middleware.UserID(c),
		ParentID: req.ParentID,
		Name:     req.Name,
	}, c.IP(), c.Get("User-Agent"))
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(folderResponse(f))
}

func (h *FolderHandler) Update(c *fiber.Ctx) error {
	var req struct {
		Name     *string `json:"name"`
		ParentID *string `json:"parent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return apierr.Respond(c, apierr.ErrBadRequest)
	}

	f, err := h.uc.Update(c.Context(), c.Params("id"), middleware.UserID(c),
		folderuc.UpdateInput{Name: req.Name, ParentID: req.ParentID})
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(folderResponse(f))
}

func (h *FolderHandler) Delete(c *fiber.Ctx) error {
	if err := h.uc.Delete(c.Context(), c.Params("id"), middleware.UserID(c),
		c.IP(), c.Get("User-Agent")); err != nil {
		return apierr.Respond(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
