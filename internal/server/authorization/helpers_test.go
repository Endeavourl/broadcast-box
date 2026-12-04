package authorization

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsHiddenStreamKey(t *testing.T) {
	require.True(t, IsHiddenStreamKey("secret_"))
	require.True(t, IsHiddenStreamKey("_"))
	require.False(t, IsHiddenStreamKey("public"))
	require.False(t, IsHiddenStreamKey("my_stream"))
	require.False(t, IsHiddenStreamKey(""))
}
