package usuarios

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFriendCode_EightUnambiguousChars(t *testing.T) {
	seen := map[string]bool{}
	for range 300 {
		code, err := newFriendCode()
		require.NoError(t, err)
		assert.Len(t, code, friendCodeLen)
		for _, r := range code {
			assert.True(t, strings.ContainsRune(friendCodeAlphabet, r), "carácter %q fuera del alfabeto", r)
		}
		assert.NotContains(t, code, "0")
		assert.NotContains(t, code, "O")
		seen[code] = true
	}
	assert.Greater(t, len(seen), 295, "con 31^8 combinaciones casi no debe repetirse")
}

func TestCanSignIn(t *testing.T) {
	assert.True(t, User{Status: StatusActive}.CanSignIn())
	assert.False(t, User{Status: StatusPendingDeletion}.CanSignIn(), "con el borrado en curso ya no entra (nv-104)")
	assert.False(t, User{Status: StatusBlocked}.CanSignIn())
	assert.False(t, User{}.CanSignIn())
}

// buscable_por_usuario nace encendido: ausente en cuentas previas a nv-34 cuenta como true.
func TestPrivacy_SearchableByUsernameDefaultsOn(t *testing.T) {
	off, on := false, true
	assert.True(t, Privacy{}.SearchableByUsername())
	assert.True(t, Privacy{UsernameSearchable: &on}.SearchableByUsername())
	assert.False(t, Privacy{UsernameSearchable: &off}.SearchableByUsername())
}
