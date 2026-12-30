package workspace_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/workspace"
)

type memWorkspaceRepo struct {
	workspaces map[uuid.UUID]workspace.Workspace
	members    map[uuid.UUID]map[uuid.UUID]string
}

func newMemWorkspaceRepo() *memWorkspaceRepo {
	return &memWorkspaceRepo{
		workspaces: make(map[uuid.UUID]workspace.Workspace),
		members:    make(map[uuid.UUID]map[uuid.UUID]string),
	}
}

func (m *memWorkspaceRepo) CreateWorkspace(_ context.Context, name, slug string, ownerID uuid.UUID) (workspace.Workspace, error) {
	for _, w := range m.workspaces {
		if w.Slug == slug {
			return workspace.Workspace{}, workspace.ErrSlugAlreadyExists
		}
	}
	w := workspace.Workspace{
		ID:        uuid.New(),
		Name:      name,
		Slug:      slug,
		OwnerID:   ownerID,
		Role:      workspace.RoleOwner,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	m.workspaces[w.ID] = w
	m.members[w.ID] = map[uuid.UUID]string{ownerID: workspace.RoleOwner}
	return w, nil
}

func (m *memWorkspaceRepo) ListWorkspacesByUser(_ context.Context, userID uuid.UUID) ([]workspace.Workspace, error) {
	var out []workspace.Workspace
	for id, w := range m.workspaces {
		if role, ok := m.members[id][userID]; ok {
			w.Role = role
			out = append(out, w)
		}
	}
	return out, nil
}

func (m *memWorkspaceRepo) GetWorkspaceByID(_ context.Context, id uuid.UUID) (workspace.Workspace, error) {
	w, ok := m.workspaces[id]
	if !ok {
		return workspace.Workspace{}, workspace.ErrWorkspaceNotFound
	}
	return w, nil
}

func (m *memWorkspaceRepo) AddMember(_ context.Context, workspaceID, userID uuid.UUID, role string) error {
	if _, ok := m.members[workspaceID]; !ok {
		m.members[workspaceID] = make(map[uuid.UUID]string)
	}
	m.members[workspaceID][userID] = role
	return nil
}

func (m *memWorkspaceRepo) GetMemberRole(_ context.Context, workspaceID, userID uuid.UUID) (string, error) {
	role, ok := m.members[workspaceID][userID]
	if !ok {
		return "", workspace.ErrMemberNotFound
	}
	return role, nil
}

func TestCreateWorkspace_AutoSlugAndOwnerRole(t *testing.T) {
	svc := workspace.NewService(newMemWorkspaceRepo())
	ownerID := uuid.New()

	ws, err := svc.Create(context.Background(), ownerID, workspace.CreateInput{
		Name: "My Cool Team!",
	})
	require.NoError(t, err)
	assert.Equal(t, "my-cool-team", ws.Slug)
	assert.Equal(t, workspace.RoleOwner, ws.Role)

	role, err := svc.GetMemberRole(context.Background(), ws.ID, ownerID)
	require.NoError(t, err)
	assert.Equal(t, workspace.RoleOwner, role)
}

func TestAddMember_Validation(t *testing.T) {
	svc := workspace.NewService(newMemWorkspaceRepo())

	err := svc.AddMember(context.Background(), uuid.New(), workspace.AddMemberInput{
		UserID: uuid.New(),
		Role:   "superadmin",
	})
	require.ErrorIs(t, err, workspace.ErrValidation)
}
