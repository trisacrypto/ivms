// Command refresh downloads the GLEIF Registration Authorities List and writes
// its codes to data/gleif-ra.txt. It is run by hand with go generate from the
// repository root, and the generated CI job fails when the committed file is
// out of date with the list.
package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	// landingPage lists the current release of the list. The CSV link on it
	// changes with each release, so the refresh finds it on the page.
	landingPage = "https://www.gleif.org/en/lei-data/code-lists/gleif-registration-authorities-list"
	outputFile  = "data/gleif-ra.txt"
	codeColumn  = "Registration Authority Code"
	retrieved   = "# retrieved: "
	userAgent   = "ivms-refresh (+https://github.com/trisacrypto/ivms)"
)

// utf8BOM is the byte order mark that starts the GLEIF CSV.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

var (
	csvLinkPattern = regexp.MustCompile(`href="(https?://[^"]*ra-list[^"]*\.csv)"`)
	codePattern    = regexp.MustCompile(`^RA[0-9]{6}$`)
)

func main() {
	out := flag.String("out", outputFile, "path of the reference data file to write")
	flag.Parse()

	if err := run(context.Background(), landingPage, *out, time.Now().UTC()); err != nil {
		fmt.Fprintf(os.Stderr, "refresh failed: %s\n", err)
		os.Exit(1)
	}
}

// run fetches the list from the landing page and writes the codes to out. The
// retrieved date in out only changes when the source or the codes change, so an
// unchanged list leaves the file byte for byte the same.
func run(ctx context.Context, landing, out string, now time.Time) error {
	page, err := fetch(ctx, landing)
	if err != nil {
		return err
	}

	source, err := findCSVLink(page)
	if err != nil {
		return err
	}

	body, err := fetch(ctx, source)
	if err != nil {
		return err
	}

	codes, err := parseCodes(body)
	if err != nil {
		return err
	}

	existing, err := os.ReadFile(out)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("could not read %s: %w", out, err)
	}

	// Render with the previous retrieval date first: if that matches the file on
	// disk, nothing has changed and the file is left alone.
	if bytes.Equal(render(source, retrievedDate(existing), codes), existing) {
		log.Printf("%s is up to date with %d codes", out, len(codes))
		return nil
	}

	content := render(source, now.Format(time.DateOnly), codes)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return fmt.Errorf("could not create the directory for %s: %w", out, err)
	}
	if err := os.WriteFile(out, content, 0o644); err != nil {
		return fmt.Errorf("could not write %s: %w", out, err)
	}

	log.Printf("wrote %d codes to %s from %s", len(codes), out, source)
	return nil
}

// fetch returns the body of a GET request to url, or an error for any status
// other than 200 OK.
func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("could not build request for %s: %w", url, err)
	}
	req.Header.Set("User-Agent", userAgent)

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w %s from %s", ErrHTTPStatus, resp.Status, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", url, err)
	}
	return body, nil
}

// findCSVLink returns the first link to a Registration Authorities CSV on the
// landing page.
func findCSVLink(page []byte) (string, error) {
	match := csvLinkPattern.FindSubmatch(page)
	if match == nil {
		return "", ErrNoCSVLink
	}
	return string(match[1]), nil
}

// parseCodes reads the GLEIF CSV and returns its Registration Authority codes,
// sorted and without duplicates. Every code must match the RA000000 format.
func parseCodes(body []byte) ([]string, error) {
	// The GLEIF file starts with a UTF-8 byte order mark, which would otherwise
	// become part of the first column name.
	body = bytes.TrimPrefix(body, utf8BOM)

	reader := csv.NewReader(bytes.NewReader(body))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("could not parse the GLEIF CSV: %w", err)
	}
	if len(rows) == 0 {
		return nil, ErrNoCodeColumn
	}

	col := -1
	for i, name := range rows[0] {
		if strings.TrimSpace(name) == codeColumn {
			col = i
			break
		}
	}
	if col < 0 {
		return nil, ErrNoCodeColumn
	}

	seen := make(map[string]struct{})
	codes := make([]string, 0, len(rows)-1)
	for n, row := range rows[1:] {
		if col >= len(row) {
			return nil, fmt.Errorf("%w: record %d has no code column", ErrInvalidCode, n+2)
		}

		code := strings.TrimSpace(row[col])
		if !codePattern.MatchString(code) {
			return nil, fmt.Errorf("%w %q in record %d", ErrInvalidCode, code, n+2)
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}

	if len(codes) == 0 {
		return nil, ErrNoCodes
	}
	sort.Strings(codes)
	return codes, nil
}

// render returns the contents of the reference data file: a header that records
// the source and the retrieval date, then one code per line.
func render(source, date string, codes []string) []byte {
	var buf bytes.Buffer
	buf.WriteString("# GLEIF Registration Authorities List\n")
	buf.WriteString("# Generated by go generate . from the repository root; do not edit by hand.\n")
	buf.WriteString("# source: " + source + "\n")
	buf.WriteString(retrieved + date + "\n")
	for _, code := range codes {
		buf.WriteString(code + "\n")
	}
	return buf.Bytes()
}

// retrievedDate returns the date recorded in an existing data file, or an empty
// string if there is none.
func retrievedDate(data []byte) string {
	for _, line := range strings.Split(string(data), "\n") {
		if date, ok := strings.CutPrefix(line, retrieved); ok {
			return date
		}
	}
	return ""
}
