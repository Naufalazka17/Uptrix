package workspace

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
	RoleViewer = "viewer"
)

var (
	ErrWorkspaceNotFound = errors.New("workspace not found")
	ErrSlugAlreadyExists = errors.New("workspace slug is already taken")
	ErrMemberNotFound    = errors.New("workspace member not found")
	ErrValidation        = errors.New("validation failed")
)

// Workspace represents a multi-tenant team or project space.
type Workspace struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	OwnerID   uuid.UUID `json:"owner_id"`
	Role      string    `json:"role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateInput holds fields to create a workspace.
type CreateInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// AddMemberInput holds fields to add a user to a workspace.
type AddMemberInput struct {
	UserID uuid.UUID `json:"user_id"`
	Role   string    `json:"role"`
}
