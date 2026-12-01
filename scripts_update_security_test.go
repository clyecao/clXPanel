package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

func TestForkArchiveRequiresReleasePin(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("requires bash")
	}
	if _, err := exec.LookPath("sha256sum"); err != nil {
		t.Skip("requires sha256sum")
	}
	const archive = "fork release"
	good := fmt.Sprintf("%x", sha256.Sum256([]byte(archive)))
	for _, tc := range []struct {
		name, content, published string
		accept                   bool
	}{
		{"release", archive, good, true},
		{"substituted package and sidecar", "other", fmt.Sprintf("%x", sha256.Sum256([]byte("other"))), false},
		{"wrong sidecar", archive, strings.Repeat("0", 64), false},
		{"missing sidecar", archive, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "release archive")
			if err := os.WriteFile(file, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.published != "" {
				if err := os.WriteFile(file+".sha256", []byte(tc.published+"  archive\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			driver := scriptFunction(t, "install.sh", "verify_fork_archive") + `
fork_archive_digest() { printf '%s\n' "$PIN"; }
verify_fork_archive "$1" "$1.sha256" amd64
`
			cmd := exec.Command(bash, "-c", driver, "--", file)
			cmd.Env = append(os.Environ(), "PIN="+good)
			if out, err := cmd.CombinedOutput(); (err == nil) != tc.accept {
				t.Fatalf("accepted=%v: %s", err == nil, out)
			}
		})
	}
}

func TestForkInstallVerifiesDownloadBeforeElevation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux installer utilities")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("requires bash")
	}
	dir := t.TempDir()
	// GitHub returns an archive with a matching sidecar, but neither matches
	// the digest shipped in the installer. Neither sudo nor root re-entry may run.
	shims := map[string]string{
		"curl": `#!/bin/sh
set -eu
while [ "$1" != "-o" ]; do shift; done
dest=$2
name=${dest##*/}
test "$3" = "https://github.com/clyecao/clXPanel/releases/download/v0.1.0/$name"
case "$name" in
    clXPanel-linux-amd64.tar.gz) printf 'substituted' > "$dest" ;;
    clXPanel-linux-amd64.tar.gz.sha256) sha256sum "${dest%.sha256}" > "$dest" ;;
    *) exit 1 ;;
esac
`,
		"uname": "#!/bin/sh\necho x86_64\n",
		"bash":  "#!/bin/sh\necho unexpected-elevation >&2\nexit 1\n",
		"sudo":  "#!/bin/sh\necho unexpected-elevation >&2\nexit 1\n",
	}
	for name, body := range shims {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(bash, "./install.sh")
	cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "Checksum mismatch") || strings.Contains(string(out), "unexpected-elevation") {
		t.Fatalf("installer did not reject the substituted download before elevation: %v\n%s", err, out)
	}
}
