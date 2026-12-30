package workspace

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Service handles workspace management business logic.
type Service struct {
	repo Repository
}

// NewService creates a new workspace Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create validates input and creates a workspace owned by userID.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, input CreateInput) (Workspace, error) {
	name := strings.TrimSpace(input.Name)
	slug := strings.ToLower(strings.TrimSpace(input.Slug))

	if name == "" {
		return Workspace{}, fmt.Errorf("%w: workspace name is required", ErrValidation)
	}
	if slug == "" {
		slug = slugify(name)
	}
	if !slugPattern.MatchString(slug) {
		return Workspace{}, fmt.Errorf("%w: slug must contain lowercase letters, numbers, and hyphens", ErrValidation)
	}

	return s.repo.CreateWorkspace(ctx, name, slug, userID)
}

// ListForUser returns all workspaces the user belongs to.
func (s *Service) ListForUser(ctx context.Context, userID uuid.UUID) ([]Workspace, error) {
	return s.repo.ListWorkspacesByUser(ctx, userID)
}

// GetByID returns a workspace by its UUID.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (Workspace, error) {
	return s.repo.GetWorkspaceByID(ctx, id)
}

// AddMember adds or updates a member's role in the workspace.
func (s *Service) AddMember(ctx context.Context, workspaceID uuid.UUID, input AddMemberInput) error {
	if input.UserID == uuid.Nil {
		return fmt.Errorf("%w: user_id is required", ErrValidation)
	}
	if !isValidRole(input.Role) {
		return fmt.Errorf("%w: invalid role %q", ErrValidation, input.Role)
	}
	return s.repo.AddMember(ctx, workspaceID, input.UserID, input.Role)
}

// GetMemberRole returns the user's role in the workspace.
func (s *Service) GetMemberRole(ctx context.Context, workspaceID, userID uuid.UUID) (string, error) {
	return s.repo.GetMemberRole(ctx, workspaceID, userID)
}

func isValidRole(role string) bool {
	switch role {
	case RoleOwner, RoleAdmin, RoleMember, RoleViewer:
		return true
	default:
		return false
	}
}

func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
