package file

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/zhak0nty/gocloud/internal/domain"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

type UploadInput struct {
	OwnerID     string
	FolderID    *string
	Name        string
	Size        int64
	ContentType string
	Reader      io.Reader
}

type UpdateInput struct {
	Name     *string
	FolderID *string
}

type UseCase struct {
	files   domain.FileRepository
	users   domain.UserRepository
	storage domain.Storage
	audit   domain.AuditRepository
}

func New(files domain.FileRepository, users domain.UserRepository, storage domain.Storage, audit domain.AuditRepository) *UseCase {
	return &UseCase{files: files, users: users, storage: storage, audit: audit}
}

func (uc *UseCase) Upload(ctx context.Context, in UploadInput, ip, ua string) (*domain.File, error) {
	user, err := uc.users.FindByID(ctx, in.OwnerID)
	if err != nil {
		return nil, err
	}
	if user.StorageUsedBytes+in.Size > user.StorageQuotaBytes {
		return nil, apierr.ErrStorageQuota
	}

	storageKey := fmt.Sprintf("%s/%s", in.OwnerID, uuid.New().String())

	if err := uc.storage.Upload(ctx, storageKey, in.Reader, in.Size, in.ContentType); err != nil {
		return nil, apierr.ErrInternal
	}

	f := &domain.File{
		OwnerID:    in.OwnerID,
		FolderID:   in.FolderID,
		Name:       in.Name,
		SizeBytes:  in.Size,
		MimeType:   in.ContentType,
		StorageKey: storageKey,
	}
	if err := uc.files.Create(ctx, f); err != nil {
		_ = uc.storage.Delete(ctx, storageKey)
		return nil, err
	}

	_ = uc.users.IncrementStorageUsed(ctx, in.OwnerID, in.Size)

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: in.OwnerID, Action: domain.ActionFileUpload,
		ResourceType: domain.ResourceFile, ResourceID: f.ID,
		IP: ip, UserAgent: ua,
		Metadata:  map[string]any{"name": in.Name, "size": in.Size},
		Timestamp: time.Now(),
	})
	return f, nil
}

func (uc *UseCase) GetDownloadURL(ctx context.Context, fileID, ownerID, ip, ua string) (string, error) {
	f, err := uc.files.FindByID(ctx, fileID)
	if err != nil {
		return "", err
	}
	if f.OwnerID != ownerID {
		return "", apierr.ErrForbidden
	}

	url, err := uc.storage.PresignedDownloadURL(ctx, f.StorageKey, time.Hour)
	if err != nil {
		return "", apierr.ErrInternal
	}

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: ownerID, Action: domain.ActionFileDownload,
		ResourceType: domain.ResourceFile, ResourceID: fileID,
		IP: ip, UserAgent: ua, Timestamp: time.Now(),
	})
	return url, nil
}

func (uc *UseCase) GetInfo(ctx context.Context, fileID, ownerID string) (*domain.File, error) {
	f, err := uc.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if f.OwnerID != ownerID {
		return nil, apierr.ErrForbidden
	}
	return f, nil
}

func (uc *UseCase) List(ctx context.Context, ownerID string, folderID *string) ([]*domain.File, error) {
	return uc.files.ListByOwnerAndFolder(ctx, ownerID, folderID)
}

func (uc *UseCase) Update(ctx context.Context, fileID, ownerID string, in UpdateInput, ip, ua string) (*domain.File, error) {
	f, err := uc.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if f.OwnerID != ownerID {
		return nil, apierr.ErrForbidden
	}

	if in.Name != nil {
		f.Name = *in.Name
	}
	if in.FolderID != nil {
		f.FolderID = in.FolderID
	}

	if err := uc.files.Update(ctx, f); err != nil {
		return nil, err
	}

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: ownerID, Action: domain.ActionFileRename,
		ResourceType: domain.ResourceFile, ResourceID: fileID,
		IP: ip, UserAgent: ua, Timestamp: time.Now(),
	})
	return f, nil
}

func (uc *UseCase) Delete(ctx context.Context, fileID, ownerID, ip, ua string) error {
	f, err := uc.files.FindByID(ctx, fileID)
	if err != nil {
		return err
	}
	if f.OwnerID != ownerID {
		return apierr.ErrForbidden
	}

	if err := uc.files.SoftDelete(ctx, fileID, ownerID); err != nil {
		return err
	}
	_ = uc.users.IncrementStorageUsed(ctx, ownerID, -f.SizeBytes)

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: ownerID, Action: domain.ActionFileDelete,
		ResourceType: domain.ResourceFile, ResourceID: fileID,
		IP: ip, UserAgent: ua, Timestamp: time.Now(),
	})
	return nil
}

func (uc *UseCase) Search(ctx context.Context, ownerID, query string) ([]*domain.File, error) {
	return uc.files.Search(ctx, ownerID, query)
}
