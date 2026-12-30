package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/auth"
	"github.com/uptrix/uptrix/internal/config"
)

type memUserRepo struct {
	users map[string]auth.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{users: make(map[string]auth.User)}
}

func (m *memUserRepo) CreateUser(_ context.Context, email, passwordHash, name string) (auth.User, error) {
	if _, exists := m.users[email]; exists {
		return auth.User{}, auth.ErrEmailAlreadyExists
	}
	u := auth.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
		Name:         name,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	m.users[email] = u
	return u, nil
}

func (m *memUserRepo) GetUserByEmail(_ context.Context, email string) (auth.User, error) {
	u, ok := m.users[email]
	if !ok {
		return auth.User{}, auth.ErrUserNotFound
	}
	return u, nil
}

func (m *memUserRepo) GetUserByID(_ context.Context, id uuid.UUID) (auth.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return auth.User{}, auth.ErrUserNotFound
}

func TestRegisterAndLogin(t *testing.T) {
	svc := auth.NewService(newMemUserRepo(), config.AuthConfig{
		JWTSecret: "test-secret-key-at-least-32-characters-long",
		JWTTTL:    time.Hour,
	})

	ctx := context.Background()
	reg, err := svc.Register(ctx, auth.RegisterInput{
		Email:    "User@Example.com",
		Password: "password123",
		Name:     "Test User",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, reg.AccessToken)
	assert.Equal(t, "Bearer", reg.TokenType)
	assert.Equal(t, "user@example.com", reg.User.Email)

	verifiedID, err := svc.VerifyToken(reg.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, reg.User.ID, verifiedID)

	loginRes, err := svc.Login(ctx, auth.LoginInput{
		Email:    "user@example.com",
		Password: "password123",
	})
	require.NoError(t, err)
	assert.Equal(t, reg.User.ID, loginRes.User.ID)

	_, err = svc.Login(ctx, auth.LoginInput{
		Email:    "user@example.com",
		Password: "wrong-password",
	})
	require.ErrorIs(t, err, auth.ErrInvalidCredentials)
}

func TestRegister_ValidationErrors(t *testing.T) {
	svc := auth.NewService(newMemUserRepo(), config.AuthConfig{
		JWTSecret: "test-secret-key-at-least-32-characters-long",
		JWTTTL:    time.Hour,
	})

	_, err := svc.Register(context.Background(), auth.RegisterInput{
		Email:    "not-an-email",
		Password: "short",
		Name:     "",
	})
	require.ErrorIs(t, err, auth.ErrValidation)
}
