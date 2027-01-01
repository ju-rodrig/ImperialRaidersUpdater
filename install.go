package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxUnpacked = 200 << 20

// installedVersion reads the version in the addon's .toc file. Empty if the addon is not there.
func installedVersion(folder string) string {
	data, err := os.ReadFile(filepath.Join(folder, addon+".toc"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if value, found := strings.CutPrefix(strings.TrimSpace(line), "## Version:"); found {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// install unpacks beside AddOns and then swaps the folders, so a failure leaves the old version in place.
// Saved settings live in WTF and are never touched.
func install(addons string, data []byte) error {
	target := filepath.Join(addons, addon)
	info, err := os.Lstat(target)
	exists := err == nil
	if exists && info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return errLinked
	}
	if err := os.MkdirAll(addons, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(addons), addon+"-update-")
	if err != nil {
		return err
	}
	if err := unpack(work, data); err != nil {
		os.RemoveAll(work)
		return err
	}
	fresh, old := filepath.Join(work, addon), filepath.Join(work, "old")
	if exists {
		if err := os.Rename(target, old); err != nil {
			os.RemoveAll(work)
			return fmt.Errorf("%w: %v", errInUse, err)
		}
	}
	if err := os.Rename(fresh, target); err != nil {
		if exists {
			if back := os.Rename(old, target); back != nil {
				return fmt.Errorf("the previous version is in %s: %w", old, back) // never delete the only copy
			}
		}
		os.RemoveAll(work)
		return fmt.Errorf("%w: %v", errInUse, err)
	}
	os.RemoveAll(work)
	return nil
}

func unpack(folder string, data []byte) error {
	box, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("%w: %v", errDamaged, err)
	}
	var total int64
	for _, file := range box.File {
		// Only ordinary files inside the addon's own folder.
		if !strings.HasPrefix(file.Name, addon+"/") || strings.Contains(file.Name, `\`) || !filepath.IsLocal(filepath.FromSlash(file.Name)) {
			return fmt.Errorf("%w: %q", errDamaged, file.Name)
		}
		path := filepath.Join(folder, filepath.FromSlash(file.Name))
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		if !file.Mode().IsRegular() {
			return fmt.Errorf("%w: %q", errDamaged, file.Name)
		}
		size, err := write(path, file, maxUnpacked-total)
		if err != nil {
			return err
		}
		total += size
	}
	if installedVersion(filepath.Join(folder, addon)) == "" {
		return fmt.Errorf("%w: no .toc file", errDamaged)
	}
	return nil
}

func write(path string, file *zip.File, left int64) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	from, err := file.Open()
	if err != nil {
		return 0, fmt.Errorf("%w: %v", errDamaged, err)
	}
	defer from.Close()
	to, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	size, err := io.Copy(to, io.LimitReader(from, left+1))
	if closing := to.Close(); err == nil {
		err = closing
	}
	if err == nil && size > left {
		err = fmt.Errorf("%w: too big", errDamaged)
	}
	return size, err
}
