package httpclient

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// TestSDKVersionMatchesChangelog guards against releasing a CHANGELOG entry
// without bumping the version reported in User-Agent and X-Tracking-Id.
func TestSDKVersionMatchesChangelog(t *testing.T) {
	file, err := os.Open("../../../CHANGELOG.md")
	if err != nil {
		t.Fatalf("open CHANGELOG.md: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "## VERSION ") {
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(line, "## VERSION "))
		if len(fields) == 0 {
			t.Fatalf("malformed CHANGELOG heading: %q", line)
		}
		if fields[0] != currentSDKVersion {
			t.Fatalf("currentSDKVersion = %q, latest CHANGELOG version = %q", currentSDKVersion, fields[0])
		}
		return
	}
	t.Fatal("no '## VERSION' heading found in CHANGELOG.md")
}
