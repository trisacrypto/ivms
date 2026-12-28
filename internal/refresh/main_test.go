package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err, "fixture %s should be readable", name)
	return data
}

func TestFindCSVLink(t *testing.T) {
	t.Run("finds the CSV and skips the changelog", func(t *testing.T) {
		link, err := findCSVLink(readFixture(t, "landing.html"))
		require.NoError(t, err, "the landing page fixture should link to a CSV")
		require.Equal(t, "https://www.gleif.org/lei-data/code-lists/gleif-registration-authorities-list/2026-09-30_ra-list-v1.9.csv", link, "the CSV link should be found, not the changelog")
	})

	t.Run("no link", func(t *testing.T) {
		_, err := findCSVLink([]byte(`<a href="https://example.org/other.csv">other</a>`))
		require.ErrorIs(t, err, ErrNoCSVLink, "a page without a RA list link should return ErrNoCSVLink")
	})
}

func TestParseCodes(t *testing.T) {
	t.Run("fixture with BOM, multi-line fields, and duplicates", func(t *testing.T) {
		codes, err := parseCodes(readFixture(t, "ra-list.csv"))
		require.NoError(t, err, "the RA list fixture should parse")
		require.Equal(t, []string{"RA000001", "RA000553", "RA777777"}, codes, "codes should be sorted and deduplicated, including placeholder codes")
	})

	testCases := []struct {
		name string
		csv  string
		err  error
	}{
		{
			name: "missing code column",
			csv:  "\"Name\",\"Country\"\n\"Foo\",\"US\"\n",
			err:  ErrNoCodeColumn,
		},
		{
			name: "empty file",
			csv:  "",
			err:  ErrNoCodeColumn,
		},
		{
			name: "header only",
			csv:  "\"Registration Authority Code\",\"Country\"\n",
			err:  ErrNoCodes,
		},
		{
			name: "code too short",
			csv:  "\"Registration Authority Code\"\n\"RA12\"\n",
			err:  ErrInvalidCode,
		},
		{
			name: "lowercase code",
			csv:  "\"Registration Authority Code\"\n\"ra000001\"\n",
			err:  ErrInvalidCode,
		},
		{
			name: "row without the code column",
			csv:  "\"Country\",\"Registration Authority Code\"\n\"US\"\n",
			err:  ErrInvalidCode,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseCodes([]byte(tc.csv))
			require.ErrorIs(t, err, tc.err, "parsing %q should fail with %v", tc.name, tc.err)
		})
	}
}

func TestRenderAndRetrievedDate(t *testing.T) {
	content := render("https://example.org/ra.csv", "2026-12-28", []string{"RA000001", "RA000553"})
	require.Equal(t, "2026-12-28", retrievedDate(content), "the retrieved date should round-trip through the header")
	require.Equal(t, "", retrievedDate(nil), "a missing file should have no retrieved date")
	require.Contains(t, string(content), "# source: https://example.org/ra.csv\n", "the source should be recorded in the header")
}

// TestRunKeepsDateWhenUnchanged runs the refresh against a local server. A run
// that finds the same codes leaves the file untouched, including its retrieved
// date, so the CI check does not fail on every day. A change to the codes
// updates the date.
func TestRunKeepsDateWhenUnchanged(t *testing.T) {
	csvBody := readFixture(t, "ra-list.csv")
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/landing":
			fmt.Fprintf(w, `<a href="%s/ra-list-test.csv">CSV</a>`, srv.URL)
		case "/ra-list-test.csv":
			w.Write(csvBody)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	out := filepath.Join(t.TempDir(), "gleif-ra.txt")
	first := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	require.NoError(t, run(context.Background(), srv.URL+"/landing", out, first), "the first refresh should succeed")

	written, err := os.ReadFile(out)
	require.NoError(t, err, "the first refresh should write the data file")
	require.Equal(t, "2026-12-28", retrievedDate(written), "the first refresh should record today's date")

	later := first.AddDate(0, 0, 3)
	require.NoError(t, run(context.Background(), srv.URL+"/landing", out, later), "a refresh with unchanged codes should succeed")
	unchanged, err := os.ReadFile(out)
	require.NoError(t, err, "the data file should still be readable")
	require.Equal(t, string(written), string(unchanged), "a refresh with unchanged codes should leave the file byte for byte the same")
}
