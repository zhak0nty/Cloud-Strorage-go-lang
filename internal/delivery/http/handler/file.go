package handler

import (
	"mime/multipart"

	"github.com/gofiber/fiber/v2"
	"github.com/zhak0nty/gocloud/internal/delivery/http/middleware"
	fileuc "github.com/zhak0nty/gocloud/internal/usecase/file"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

type FileHandler struct{ uc *fileuc.UseCase }

func NewFileHandler(uc *fileuc.UseCase) *FileHandler {
	return &FileHandler{uc: uc}
}

func (h *FileHandler) Upload(c *fiber.Ctx) error {
	ownerID := middleware.UserID(c)

	fh, err := c.FormFile("file")
	if err != nil {
		return apierr.Respond(c, apierr.ErrBadRequest)
	}

	f, err := fh.Open()
	if err != nil {
		return apierr.Respond(c, apierr.ErrInternal)
	}
	defer func(f multipart.File) { _ = f.Close() }(f)

	contentType := fh.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	var folderID *string
	if fid := c.FormValue("folder_id"); fid != "" {
		folderID = &fid
	}

	file, err := h.uc.Upload(c.Context(), fileuc.UploadInput{
		OwnerID:     ownerID,
		FolderID:    folderID,
		Name:        fh.Filename,
		Size:        fh.Size,
		ContentType: contentType,
		Reader:      f,
	}, c.IP(), c.Get("User-Agent"))
	if err != nil {
		return apierr.Respond(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fileResponse(file))
}

func (h *FileHandler) Download(c *fiber.Ctx) error {
	url, err := h.uc.GetDownloadURL(c.Context(),
		c.Params("id"), middleware.UserID(c),
		c.IP(), c.Get("User-Agent"))
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(fiber.Map{"url": url})
}

func (h *FileHandler) Info(c *fiber.Ctx) error {
	f, err := h.uc.GetInfo(c.Context(), c.Params("id"), middleware.UserID(c))
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(fileResponse(f))
}

func (h *FileHandler) Update(c *fiber.Ctx) error {
	var req struct {
		Name     *string `json:"name"`
		FolderID *string `json:"folder_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return apierr.Respond(c, apierr.ErrBadRequest)
	}

	f, err := h.uc.Update(c.Context(), c.Params("id"), middleware.UserID(c),
		fileuc.UpdateInput{Name: req.Name, FolderID: req.FolderID},
		c.IP(), c.Get("User-Agent"))
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(fileResponse(f))
}

func (h *FileHandler) Delete(c *fiber.Ctx) error {
	if err := h.uc.Delete(c.Context(), c.Params("id"), middleware.UserID(c),
		c.IP(), c.Get("User-Agent")); err != nil {
		return apierr.Respond(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *FileHandler) Search(c *fiber.Ctx) error {
	q := c.Query("q")
	if q == "" {
		return apierr.Respond(c, apierr.ErrBadRequest)
	}
	files, err := h.uc.Search(c.Context(), middleware.UserID(c), q)
	if err != nil {
		return apierr.Respond(c, err)
	}
	result := make([]fiber.Map, len(files))
	for i, f := range files {
		result[i] = fileResponse(f)
	}
	return c.JSON(result)
}
