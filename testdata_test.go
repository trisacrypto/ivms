package ivms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestTestdataIsJSON checks that the bundled schema and every example in
// testdata parse as JSON, so that a broken copy is caught before later stories
// depend on it. Validation of the examples against the schema is done by the
// validation stories, not here.
func TestTestdataIsJSON(t *testing.T) {
	examples, err := filepath.Glob(filepath.Join("testdata", "examples", "*.json"))
	require.NoError(t, err, "examples glob should be a valid pattern")
	require.NotEmpty(t, examples, "testdata/examples should hold at least one example")

	files := append([]string{filepath.Join("testdata", "ivms101.bundle.json")}, examples...)
	for _, path := range files {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err, "test data file %s should be readable", path)
			require.True(t, json.Valid(data), "test data file %s should be valid JSON", path)
		})
	}
}
