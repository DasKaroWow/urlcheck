package internal

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/urfave/cli/v3"
)

func runParseArgs(t *testing.T, argv []string) (ParsedArgs, error) {
	t.Helper()

	var got ParsedArgs
	var gotErr error

	cmd := &cli.Command{
		Name: "urlcheck",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "file"},
			&cli.IntFlag{Name: "workers", Value: 10},
			&cli.DurationFlag{Name: "timeout", Value: 5 * time.Second},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			got, gotErr = ParseArgs(c)
			return gotErr
		},
	}

	err := cmd.Run(context.Background(), append([]string{"urlcheck"}, argv...))
	if err != nil {
		return got, err
	}

	return got, gotErr
}

func TestParseArgsWithPositionalURLs(t *testing.T) {
	got, err := runParseArgs(t, []string{
		"--workers", "3",
		"--timeout", "2s",
		"https://a.com",
		"https://b.com",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if got.Workers != 3 {
		t.Fatalf("expected workers=3, got %d", got.Workers)
	}
	if got.Timeout != 2*time.Second {
		t.Fatalf("expected timeout=2s, got %v", got.Timeout)
	}

	want := []string{"https://a.com", "https://b.com"}
	if len(got.URLs) != len(want) {
		t.Fatalf("expected %d URLs, got %d", len(want), len(got.URLs))
	}
	for i := range want {
		if got.URLs[i] != want[i] {
			t.Fatalf("expected URL %q at index %d, got %q", want[i], i, got.URLs[i])
		}
	}
}

func TestParseArgsWithFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "urls.txt")
	data := "https://a.com\n\n  https://b.com  \n"
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	got, err := runParseArgs(t, []string{
		"--file", path,
		"--workers", "4",
		"--timeout", "3s",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	want := []string{"https://a.com", "https://b.com"}
	if len(got.URLs) != len(want) {
		t.Fatalf("expected %d URLs, got %d", len(want), len(got.URLs))
	}
	for i := range want {
		if got.URLs[i] != want[i] {
			t.Fatalf("expected URL %q at index %d, got %q", want[i], i, got.URLs[i])
		}
	}
	if got.Workers != 4 {
		t.Fatalf("expected workers=4, got %d", got.Workers)
	}
	if got.Timeout != 3*time.Second {
		t.Fatalf("expected timeout=3s, got %v", got.Timeout)
	}
}

func TestParseArgsFileAndPositionalAreMutuallyExclusive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "urls.txt")
	if err := os.WriteFile(path, []byte("https://a.com\n"), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	_, err := runParseArgs(t, []string{
		"--file", path,
		"https://b.com",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "cannot use positional URLs and --file together") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseArgsEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "urls.txt")
	if err := os.WriteFile(path, []byte("\n   \n\t\n"), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	_, err := runParseArgs(t, []string{"--file", path})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "does not contain any URLs") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseArgsMissingFile(t *testing.T) {
	_, err := runParseArgs(t, []string{
		"--file", filepath.Join(t.TempDir(), "missing.txt"),
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to read file") {
		t.Fatalf("unexpected error: %v", err)
	}
}
