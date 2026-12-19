package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestService_FindIDByEmail(t *testing.T) {
	svc := New(stubRepo{users: map[string]User{
		"alice@example.com": {ID: 42, Email: "alice@example.com"},
	}})

	t.Run("found", func(t *testing.T) {
		id, err := svc.FindIDByEmail("alice@example.com")
		require.NoError(t, err)
		assert.Equal(t, int64(42), id)
	})

	t.Run("not found", func(t *testing.T) {
		id, err := svc.FindIDByEmail("nobody@example.com")
		assert.ErrorIs(t, err, ErrNotFound)
		assert.Zero(t, id)
	})
}
