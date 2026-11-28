package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrPrivatePermissions marks a failure that must not delete/refetch a secret cache.
var ErrPrivatePermissions = errors.New("private file permission migration failed")

func ensureParentDir(filename string) error {
	dir := filepath.Dir(filename)
	if dir == "." || dir == "" {
		return nil
	}
	return EnsurePrivateParents(dir)
}

func FileRead(filename string, ref interface{}) error {
	data, err := PlainFileRead(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, ref)
}

func FileWrite(filename string, ref interface{}, mode os.FileMode) error {
	data, err := json.MarshalIndent(ref, "", "  ")
	if err != nil {
		return err
	}
	return PlainFileWrite(filename, data, mode)
}

func PlainFileRead(filename string) ([]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, &os.PathError{Op: "read private file", Path: filename, Err: os.ErrInvalid}
	}
	if runtime.GOOS != "windows" {
		if err := file.Chmod(0600); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrPrivatePermissions, err)
		}
	}
	return io.ReadAll(file)
}

func PlainFileWrite(filename string, data []byte, mode os.FileMode) error {
	if err := ensureParentDir(filename); err != nil {
		return err
	}

	dir := filepath.Dir(filename)
	base := filepath.Base(filename)
	temp, err := os.CreateTemp(dir, "."+base+".tmp-*")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tempName)
		}
	}()

	if err := temp.Chmod(mode); err != nil {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		_ = os.Remove(filename)
	}
	if err := os.Rename(tempName, filename); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func FileRemove(filename string) error {
	err := os.Remove(filename)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

func IsJSONSyntaxError(err error) bool {
	if err == nil {
		return false
	}

	var syntaxErr *json.SyntaxError
	if strings.Contains(strings.ToLower(err.Error()), "unexpected end of json input") {
		return true
	}
	return errors.As(err, &syntaxErr)
}

// EnsurePrivateParents creates private directories without chmodding shared ancestors.
func EnsurePrivateParents(dir string) error {
	info, err := os.Stat(dir)
	if err == nil {
		if !info.IsDir() {
			return &os.PathError{Op: "private directory", Path: dir, Err: os.ErrInvalid}
		}
		if filepath.Base(dir) == ".GoSungrow" && runtime.GOOS != "windows" {
			return os.Chmod(dir, 0700)
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return err
	}
	parent := filepath.Dir(dir)
	if parent != dir {
		if err := EnsurePrivateParents(parent); err != nil {
			return err
		}
	}
	return os.Mkdir(dir, 0700)
}
