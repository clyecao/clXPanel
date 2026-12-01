package network

import (
	"path/filepath"
	"testing"
)

func TestConfiguredTLSRequiresBothFiles(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.pem")
	for _, pair := range [][2]string{{missing, ""}, {"", missing}, {missing, missing}} {
		if _, err := ServerTLSConfig(pair[0], pair[1]); err == nil {
			t.Fatal("unloadable TLS pair accepted")
		}
	}
	if cfg, err := ServerTLSConfig("", ""); cfg != nil || err != nil {
		t.Fatal("explicit HTTP mode unavailable")
	}
}
