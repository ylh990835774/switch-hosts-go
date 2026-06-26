//go:build windows

package hosts

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func renameOverwrite(old, new string) error {
	from, err := windows.UTF16PtrFromString(old)
	if err != nil {
		return fmt.Errorf("convert old path: %w", err)
	}
	to, err := windows.UTF16PtrFromString(new)
	if err != nil {
		return fmt.Errorf("convert new path: %w", err)
	}
	if err := windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH); err != nil {
		return fmt.Errorf("MoveFileEx: %w", err)
	}
	return nil
}

func writeHostsDirect(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("open hosts: %w", err)
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return fmt.Errorf("write hosts: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return fmt.Errorf("fsync hosts: %w", err)
	}
	return f.Close()
}

func removeFile(path string) error {
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
