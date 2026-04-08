package internal

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestCheckURLSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	defer server.Close()

	client := SetupClient(2 * time.Second)
	result := CheckURL(client, server.URL)

	if result.Err != nil {
		t.Fatalf("expected nil error, got %v", result.Err)
	}
	if result.StatusCode != http.StatusTeapot {
		t.Fatalf("expected status %d, got %d", http.StatusTeapot, result.StatusCode)
	}
	if result.URL != server.URL {
		t.Fatalf("expected URL %q, got %q", server.URL, result.URL)
	}
	if result.Duration <= 0 {
		t.Fatalf("expected positive duration, got %v", result.Duration)
	}
}

func TestCheckURLHTTPErrorStatusIsNotRequestError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := SetupClient(2 * time.Second)
	result := CheckURL(client, server.URL)

	if result.Err != nil {
		t.Fatalf("expected nil error for HTTP 500, got %v", result.Err)
	}
	if result.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, result.StatusCode)
	}
}

func TestCheckURLTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := SetupClient(50 * time.Millisecond)
	result := CheckURL(client, server.URL)

	if result.Err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if result.StatusCode != 0 {
		t.Fatalf("expected zero status code on timeout, got %d", result.StatusCode)
	}
	if !strings.Contains(formatError(result.Err), "deadline exceeded") {
		t.Fatalf("expected timeout error, got %q", formatError(result.Err))
	}
}

func TestCheckURLBadURL(t *testing.T) {
	client := SetupClient(2 * time.Second)
	result := CheckURL(client, "://bad-url")

	if result.Err == nil {
		t.Fatal("expected error for invalid URL, got nil")
	}
}

func TestFormatError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "nil",
			err:  nil,
			want: "",
		},
		{
			name: "plain error",
			err:  errors.New("boom"),
			want: "boom",
		},
		{
			name: "url error unwraps nested error",
			err: &url.Error{
				Op:  "Get",
				URL: "https://example.com",
				Err: errors.New("context deadline exceeded"),
			},
			want: "context deadline exceeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatError(tt.err)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestFormatResultSuccess(t *testing.T) {
	result := Result{
		URL:        "https://example.com",
		StatusCode: http.StatusOK,
		Duration:   198 * time.Millisecond,
	}

	got := FormatResult(result)

	for _, part := range []string{"OK", "200", "198ms", "https://example.com"} {
		if !strings.Contains(got, part) {
			t.Fatalf("expected output %q to contain %q", got, part)
		}
	}
	if strings.Contains(got, "FAIL") {
		t.Fatalf("did not expect FAIL in output %q", got)
	}
}

func TestFormatResultFailure(t *testing.T) {
	result := Result{
		URL:      "https://example.invalid",
		Duration: 5 * time.Second,
		Err: &url.Error{
			Op:  "Get",
			URL: "https://example.invalid",
			Err: errors.New("context deadline exceeded"),
		},
	}

	got := FormatResult(result)

	for _, part := range []string{"FAIL", "---", "5s", "https://example.invalid", "context deadline exceeded"} {
		if !strings.Contains(got, part) {
			t.Fatalf("expected output %q to contain %q", got, part)
		}
	}
}

func TestBeginProcessReturnsResultForEachURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	args := ParsedArgs{
		URLs:    []string{server.URL + "/1", server.URL + "/2", server.URL + "/3"},
		Workers: 2,
		Timeout: time.Second,
	}

	client := SetupClient(args.Timeout)
	results := BeginProcess(client, args)

	seen := make(map[string]bool, len(args.URLs))
	count := 0
	for result := range results {
		count++
		seen[result.URL] = true
		if result.Err != nil {
			t.Fatalf("unexpected error for %q: %v", result.URL, result.Err)
		}
		if result.StatusCode != http.StatusNoContent {
			t.Fatalf("expected status %d, got %d", http.StatusNoContent, result.StatusCode)
		}
	}

	if count != len(args.URLs) {
		t.Fatalf("expected %d results, got %d", len(args.URLs), count)
	}
	for _, u := range args.URLs {
		if !seen[u] {
			t.Fatalf("missing result for %q", u)
		}
	}
}
