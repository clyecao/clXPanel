package sub

import (
	"path/filepath"
	"testing"

	"github.com/mhsanaei/3x-ui/v3/internal/database/dbtest"
)

func TestInvalidSubscriptionCertificatePreventsStartup(t *testing.T) {
	dbtest.InitDB(t, filepath.Join(t.TempDir(), "sub.db"))
	s := NewServer()
	if err := s.settingService.SetSubKeyFile(filepath.Join(t.TempDir(), "missing.pem")); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err == nil || s.listener != nil {
		t.Fatal("invalid key must prevent the subscription server from listening")
	}
}
