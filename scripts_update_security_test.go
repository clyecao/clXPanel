package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpstreamArchiveRequiresPublishedAndPinnedDigests(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("requires bash")
	}
	if _, err := exec.LookPath("sha256sum"); err != nil {
		t.Skip("requires sha256sum")
	}
	const archive = "test release"
	good := fmt.Sprintf("%x", sha256.Sum256([]byte(archive)))
	bad := strings.Repeat("0", 64)
	for _, script := range []string{"install.sh", "update.sh"} {
		check := scriptFunction(t, script, "verify_release_checksum")
		for _, tc := range []struct {
			name, status, published, pin string
			accept                       bool
		}{
			{"all match", "200", good, good, true},
			{"missing sidecar", "404", "", good, false},
			{"wrong sidecar", "200", bad, good, false},
			{"wrong trusted pin", "200", good, bad, false},
		} {
			t.Run(script+"/"+tc.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "release archive")
				if err := os.WriteFile(path, []byte(archive), 0o600); err != nil {
					t.Fatal(err)
				}
				driver := check + `
upstream_sha256=$4
curl() {
    printf '%s\n' "$PUBLISHED" > "$ARCHIVE.sha256"
    printf '%s' "$STATUS"
}
curl_bin=(curl)
ARCHIVE=$1 STATUS=$2 PUBLISHED=$3
verify_release_checksum unused "$ARCHIVE"
`
				cmd := exec.Command(bash, "-c", driver, "--", path, tc.status, tc.published, tc.pin)
				out, err := cmd.CombinedOutput()
				if (err == nil) != tc.accept {
					t.Fatalf("accepted=%v: %s", err == nil, out)
				}
				if _, err := os.Stat(path); (err == nil) != tc.accept {
					t.Fatalf("archive left after check: %v", err == nil)
				}
			})
		}
	}
}
