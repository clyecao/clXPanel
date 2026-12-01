package database

import (
	"path/filepath"
	"testing"

	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
)

func TestUpgradeRealityScanCandidates(t *testing.T) {
	const key = "realityScanCandidates"
	for _, tc := range []struct {
		name, value string
		wantRows    int64
	}{
		{"saved factory list", legacyRealityScanCandidates, 0},
		{"custom list containing a CDN", "www.cloudflare.com:443,custom.example:8443", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initMigrateDB(t)
			if err := db.Where("seeder_name = ?", realityScanCandidatesSeeder).Delete(&model.HistoryOfSeeders{}).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Create(&model.Setting{Key: key, Value: tc.value}).Error; err != nil {
				t.Fatal(err)
			}
			if err := runSeeders(false); err != nil {
				t.Fatal(err)
			}
			var count int64
			if err := db.Model(&model.Setting{}).Where("key = ? AND value = ?", key, tc.value).Count(&count).Error; err != nil || count != tc.wantRows {
				t.Fatalf("stored candidate rows = %d, want %d, err = %v", count, tc.wantRows, err)
			}
			if count == 0 {
				// An operator can explicitly restore the old list after upgrading.
				if err := db.Create(&model.Setting{Key: key, Value: tc.value}).Error; err != nil {
					t.Fatal(err)
				}
			}
			if err := runSeeders(false); err != nil {
				t.Fatal(err)
			}
			var setting model.Setting
			if err := db.Where("key = ?", key).First(&setting).Error; err != nil || setting.Value != tc.value {
				t.Fatalf("candidate list after restart = %q, want %q, err = %v", setting.Value, tc.value, err)
			}
		})
	}
}

func TestFreshInstallFastPathMarksResetIpLimitSeeder(t *testing.T) {
	if err := InitDB(filepath.Join(t.TempDir(), "x-ui.db")); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB() })

	if err := db.Where("1 = 1").Delete(&model.HistoryOfSeeders{}).Error; err != nil {
		t.Fatalf("reset seeder history: %v", err)
	}
	if err := db.Where("1 = 1").Delete(&model.User{}).Error; err != nil {
		t.Fatalf("reset users: %v", err)
	}

	if err := runSeeders(true); err != nil {
		t.Fatalf("runSeeders: %v", err)
	}

	var cnt int64
	if err := db.Model(&model.HistoryOfSeeders{}).
		Where("seeder_name = ?", "ResetIpLimitNoFail2ban").
		Count(&cnt).Error; err != nil {
		t.Fatalf("count seeder history: %v", err)
	}
	if cnt != 1 {
		t.Fatal("fresh-install fast path must mark ResetIpLimitNoFail2ban done so it cannot wipe admin-set IP limits on the next boot")
	}
}
