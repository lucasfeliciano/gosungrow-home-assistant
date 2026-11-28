package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDashboardPublicAssetDirectoriesRemainTraversable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX modes")
	}
	root := t.TempDir()
	public := filepath.Join(root, "www", "gosungrow")
	if err := os.MkdirAll(public, 0700); err != nil {
		t.Fatal(err)
	}
	_, _, err := installDashboardCardAsset(filepath.Join("..", "addon", "gosungrow", "assets"), []string{root})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(root, "www"), public} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0755 {
			t.Fatalf("public directory mode=%o", info.Mode().Perm())
		}
	}
}
