package folder

import (
	"context"
	"time"

	"github.com/zhak0nty/gocloud/internal/domain"
	"github.com/zhak0nty/gocloud/pkg/apierr"
)

type CreateInput struct {
	OwnerID  string
	ParentID *string
	Name     string
}

type UpdateInput struct {
	Name     *string
	ParentID *string
}

type FolderContents struct {
	Folder  *domain.Folder
	Folders []*domain.Folder
	Files   []*domain.File
}

type UseCase struct {
	folders domain.FolderRepository
	files   domain.FileRepository
	audit   domain.AuditRepository
}

func New(folders domain.FolderRepository, files domain.FileRepository, audit domain.AuditRepository) *UseCase {
	return &UseCase{folders: folders, files: files, audit: audit}
}

func (uc *UseCase) Create(ctx context.Context, in CreateInput, ip, ua string) (*domain.Folder, error) {
	if in.ParentID != nil {
		parent, err := uc.folders.FindByID(ctx, *in.ParentID)
		if err != nil {
			return nil, err
		}
		if parent.OwnerID != in.OwnerID {
			return nil, apierr.ErrForbidden
		}
	}

	f := &domain.Folder{
		OwnerID:  in.OwnerID,
		ParentID: in.ParentID,
		Name:     in.Name,
	}
	if err := uc.folders.Create(ctx, f); err != nil {
		return nil, err
	}

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: in.OwnerID, Action: domain.ActionFolderCreate,
		ResourceType: domain.ResourceFolder, ResourceID: f.ID,
		IP: ip, UserAgent: ua, Timestamp: time.Now(),
	})
	return f, nil
}

func (uc *UseCase) ListContents(ctx context.Context, ownerID string, folderID *string) (*FolderContents, error) {
	var folder *domain.Folder
	if folderID != nil {
		var err error
		folder, err = uc.folders.FindByID(ctx, *folderID)
		if err != nil {
			return nil, err
		}
		if folder.OwnerID != ownerID {
			return nil, apierr.ErrForbidden
		}
	}

	subFolders, err := uc.folders.ListByOwnerAndParent(ctx, ownerID, folderID)
	if err != nil {
		return nil, err
	}

	files, err := uc.files.ListByOwnerAndFolder(ctx, ownerID, folderID)
	if err != nil {
		return nil, err
	}

	return &FolderContents{Folder: folder, Folders: subFolders, Files: files}, nil
}

func (uc *UseCase) Update(ctx context.Context, folderID, ownerID string, in UpdateInput) (*domain.Folder, error) {
	f, err := uc.folders.FindByID(ctx, folderID)
	if err != nil {
		return nil, err
	}
	if f.OwnerID != ownerID {
		return nil, apierr.ErrForbidden
	}

	if in.Name != nil {
		f.Name = *in.Name
	}
	if in.ParentID != nil {
		f.ParentID = in.ParentID
	}

	if err := uc.folders.Update(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (uc *UseCase) Delete(ctx context.Context, folderID, ownerID, ip, ua string) error {
	f, err := uc.folders.FindByID(ctx, folderID)
	if err != nil {
		return err
	}
	if f.OwnerID != ownerID {
		return apierr.ErrForbidden
	}

	if err := uc.folders.SoftDelete(ctx, folderID, ownerID); err != nil {
		return err
	}

	_ = uc.audit.Log(ctx, &domain.AuditEvent{
		UserID: ownerID, Action: domain.ActionFolderDelete,
		ResourceType: domain.ResourceFolder, ResourceID: folderID,
		IP: ip, UserAgent: ua, Timestamp: time.Now(),
	})
	return nil
}
