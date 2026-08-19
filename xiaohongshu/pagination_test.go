package xiaohongshu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppendUniqueFeeds(t *testing.T) {
	seen := make(map[string]struct{})
	got := appendUniqueFeeds(nil, seen, []Feed{
		{ID: "note-1"},
		{ID: "note-2"},
		{ID: ""},
	}, 3)
	got = appendUniqueFeeds(got, seen, []Feed{
		{ID: "note-2"},
		{ID: "note-3"},
		{ID: "note-4"},
	}, 3)

	require.Equal(t, []string{"note-1", "note-2", "note-3"}, []string{got[0].ID, got[1].ID, got[2].ID})
}

func TestAppendUniqueFeedsFallsBackToToken(t *testing.T) {
	seen := make(map[string]struct{})
	got := appendUniqueFeeds(nil, seen, []Feed{
		{XsecToken: "token-1"},
		{XsecToken: "token-1"},
		{XsecToken: "token-2"},
	}, 10)

	require.Len(t, got, 2)
	require.Equal(t, "token-1", got[0].XsecToken)
	require.Equal(t, "token-2", got[1].XsecToken)
}
