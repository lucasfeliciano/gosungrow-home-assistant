package output

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIsJSONSyntaxError(t *testing.T) {
	if !IsJSONSyntaxError(&json.SyntaxError{}) {
		t.Fatal("expected JSON syntax errors to be detected")
	}
	if !IsJSONSyntaxError(json.Unmarshal([]byte(""), &map[string]string{})) {
		t.Fatal("expected empty JSON input to be detected")
	}
}

func TestPlainFileWriteReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if err := os.WriteFile(path, []byte(`{"old":true}`), 0600); err != nil {
		t.Fatalf("failed to seed file: %v", err)
	}

	if err := PlainFileWrite(path, []byte(`{"new":true}`), 0600); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if string(got) != `{"new":true}` {
		t.Fatalf("unexpected file content: %q", got)
	}
}

func TestPrivateFilePermissionMigration(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX modes")
	}
	parent := t.TempDir()
	path := filepath.Join(parent, ".GoSungrow", "cache", "login.json")
	if err := PlainFileWrite(path, []byte(`{"token":"synthetic"}`), DefaultFileMode); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Dir(path), filepath.Dir(filepath.Dir(path))} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0700 {
			t.Fatalf("private directory mode=%o", info.Mode().Perm())
		}
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := PlainFileRead(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("secret file mode=%o", info.Mode().Perm())
	}
	public := filepath.Join(parent, "public.js")
	if err := PlainFileWrite(public, []byte("public"), 0644); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(public)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0644 {
		t.Fatalf("public asset mode=%o", info.Mode().Perm())
	}
}
