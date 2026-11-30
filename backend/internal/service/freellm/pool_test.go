package freellm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSeedCatalog_NonEmptyAndUnique(t *testing.T) {
	got := SeedCatalog()
	assert.Greater(t, len(got), 5)
	seen := map[string]bool{}
	for _, p := range got {
		assert.False(t, seen[p.ID], "duplicate provider id: %s", p.ID)
		seen[p.ID] = true
		assert.NotEmpty(t, p.BaseURL)
		assert.NotEmpty(t, p.Name)
		assert.NotEmpty(t, p.Protocol)
	}
	// first entry is the keyless one (zero-credential bootstrapping)
	assert.Equal(t, AuthNone, got[0].AuthScheme)
}

func TestFind(t *testing.T) {
	p := Find("groq")
	assert.NotNil(t, p)
	assert.Equal(t, "Groq", p.Name)
	assert.Nil(t, Find("does-not-exist"))
}
