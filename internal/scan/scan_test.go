package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanOnlyPrimarySaves(t *testing.T) {
	root := t.TempDir()
	account := filepath.Join(root, "84412171")
	if err := os.Mkdir(account, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"user1.dat", "user2.dat", "user3.dat", "user2.dat.bak1", "user2_1.0.30000.dat", "shared.dat", "steam_autocloud.vdf"} {
		if err := os.WriteFile(filepath.Join(account, name), []byte("data"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(account, "shared.dat"), filepath.Join(account, "user4.dat")); err != nil {
		t.Fatal(err)
	}
	saves, err := ScanDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(saves) != 3 {
		t.Fatalf("expected only 3 primary saves, got %d: %+v", len(saves), saves)
	}
	for _, save := range saves {
		if save.Name != "user1.dat" && save.Name != "user2.dat" && save.Name != "user3.dat" {
			t.Fatalf("unexpected save: %s", save.Name)
		}
	}
}
