package tests

import (
	"bufio"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DasKaroWow/urlcheck/internal"
)

func TestPreparedURLList(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	path := "urls.txt"
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open %s: %v", path, err)
	}
	defer file.Close()

	client := internal.SetupClient(3 * time.Second)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		u := strings.TrimSpace(scanner.Text())
		if u == "" || strings.HasPrefix(u, "#") {
			continue
		}

		result := internal.CheckURL(client, u)
		t.Logf("%s", internal.FormatResult(result))
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("failed to scan file: %v", err)
	}
}
