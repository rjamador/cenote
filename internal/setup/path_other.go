//go:build !windows

package setup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// forgetFolder undoes what install.sh does to make terminals find the program.
func forgetFolder(dir string) (cleaned []string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	or := func(variable, other string) string {
		if value := os.Getenv(variable); value != "" {
			return value
		}
		return other
	}
	want, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	// The same folder can be written in more than one way, because of links.
	ours := func(path string) bool {
		got, err := os.Stat(path)
		return err == nil && os.SameFile(got, want)
	}

	for _, path := range []string{
		filepath.Join(or("ZDOTDIR", home), ".zshrc"),
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".profile"),
	} {
		before, readErr := os.ReadFile(path)
		if readErr != nil || withoutFolder(string(before), ours) == string(before) {
			continue
		}
		if e := change(path, func(profile []byte) ([]byte, error) {
			return []byte(withoutFolder(string(profile), ours)), nil
		}); e != nil {
			err = errors.Join(err, e)
			continue
		}
		cleaned = append(cleaned, path)
	}

	// The one for fish is a file of its own.
	fish := filepath.Join(or("XDG_CONFIG_HOME", filepath.Join(home, ".config")), "fish", "conf.d", "cenote.fish")
	if data, readErr := os.ReadFile(fish); readErr == nil {
		_, folder, _ := strings.Cut(string(bytes.TrimSpace(data)), `fish_add_path --path "`)
		if ours(strings.TrimSuffix(folder, `"`)) {
			if e := os.Remove(fish); e != nil {
				return cleaned, errors.Join(err, e)
			}
			cleaned = append(cleaned, fish)
		}
	}
	return cleaned, err
}
