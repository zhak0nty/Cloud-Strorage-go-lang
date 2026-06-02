package domain

import (
	"context"
	"time"
)

type AuditAction string

const (
	ActionLogin        AuditAction = "auth.login"
	ActionLogout       AuditAction = "auth.logout"
	ActionRegister     AuditAction = "auth.register"
	ActionFileUpload   AuditAction = "file.upload"
	ActionFileDownload AuditAction = "file.download"
	ActionFileDelete   AuditAction = "file.delete"
	ActionFileRename   AuditAction = "file.rename"
	ActionFolderCreate AuditAction = "folder.create"
	ActionFolderDelete AuditAction = "folder.delete"
	ActionShareCreate  AuditAction = "share.create"
)

type AuditEvent struct {
	ID           string         `bson:"_id,omitempty"`
	UserID       string         `bson:"user_id"`
	Action       AuditAction    `bson:"action"`
	ResourceType ResourceType   `bson:"resource_type,omitempty"`
	ResourceID   string         `bson:"resource_id,omitempty"`
	IP           string         `bson:"ip"`
	UserAgent    string         `bson:"user_agent"`
	Metadata     map[string]any `bson:"metadata,omitempty"`
	Timestamp    time.Time      `bson:"ts"`
}

type AuditRepository interface {
	Log(ctx context.Context, e *AuditEvent) error
	List(ctx context.Context, filter AuditFilter) ([]*AuditEvent, int64, error)
}

type AuditFilter struct {
	UserID   string
	Action   AuditAction
	Page     int
	PageSize int
}
