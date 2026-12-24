package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubRepo — тест-дабл (стаб) репозитория:
// сервис тестируется БЕЗ реальной базы данных.
type stubRepo struct {
	users map[string]User
}

func (r stubRepo) ByEmail(email string) (User, error) {
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func newTestService() *Service {
	return New(stubRepo{users: map[string]User{
		"alice@example.com": {ID: 1, Email: "alice@example.com"},
		"bob@example.com":   {ID: 2, Email: "bob@example.com"},
	}})
}

// TestService_FindIDByEmail — успех и ошибка через testify.
func TestService_FindIDByEmail(t *testing.T) {
	svc := newTestService()

	t.Run("found", func(t *testing.T) {
		id, err := svc.FindIDByEmail("alice@example.com")
		require.NoError(t, err)
		assert.Equal(t, int64(1), id)
	})

	t.Run("found second user", func(t *testing.T) {
		id, err := svc.FindIDByEmail("bob@example.com")
		require.NoError(t, err)
		assert.Equal(t, int64(2), id)
	})

	t.Run("not found", func(t *testing.T) {
		id, err := svc.FindIDByEmail("nobody@example.com")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrNotFound)
		assert.Equal(t, int64(0), id)
	})

	t.Run("empty email", func(t *testing.T) {
		id, err := svc.FindIDByEmail("")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrNotFound)
		assert.Equal(t, int64(0), id)
	})
}
