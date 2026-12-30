package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Mentioned says if the settings of the client name Cenote, or cannot be read. It
// is for files that State does not understand.
func (c Client) Mentioned() bool {
	config, err := os.ReadFile(c.Path)
	return err != nil && !errors.Is(err, os.ErrNotExist) || strings.Contains(string(config), name)
}

// RemoveProgram deletes the program, although it may be the one that is running,
// and takes its folder out of the PATH if the installer put it there and nothing
// else is in it. It returns where the PATH was changed.
func RemoveProgram(path string) (cleaned []string, err error) {
	dir := filepath.Dir(path)
	old, _ := filepath.Glob(path + ".*.old") // the Windows installer leaves them
	for _, p := range old {
		os.Remove(p) // it fails if it is still running
	}
	if err := remove(path); err != nil {
		if runtime.GOOS != "windows" {
			return nil, err
		}
		// Windows does not delete a running program, but lets it be moved. It
		// empties its temporary folder by itself.
		aside := filepath.Join(os.TempDir(), fmt.Sprintf("cenote-%d.old", os.Getpid()))
		if os.Rename(path, aside) != nil {
			return nil, err
		}
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) > 0 {
		return nil, err
	}
	cleaned, err = forgetFolder(dir)
	if filepath.Base(dir) == name {
		err = errors.Join(err, os.Remove(dir))
	}
	return cleaned, err
}

// RemoveMemories deletes the database for good, and its folder if it is ours.
func RemoveMemories(db string) error {
	// The first one is the only one that matters: without it, the others are not
	// memories, and they may not exist.
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := remove(db + suffix); err != nil {
			return err
		}
	}
	if dir := filepath.Dir(db); filepath.Base(dir) == "."+name {
		os.Remove(dir) // it stays if there is something else in it
	}
	return nil
}

// remove deletes a file and, if it is a link, also what it points to.
func remove(path string) error {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		real = path
	}
	for _, p := range []string{real, path} {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// withoutFolder takes out of a profile of the terminal the lines that install.sh
// added: an empty one, "# Cenote", and the one that names the folder.
func withoutFolder(profile string, ours func(dir string) bool) string {
	lines := strings.SplitAfter(profile, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		if lines[i] == "# Cenote\n" && i+1 < len(lines) {
			dir, isPath := strings.CutPrefix(strings.TrimSpace(lines[i+1]), `export PATH="`)
			dir, isOurs := strings.CutSuffix(dir, `:$PATH"`)
			if isPath && isOurs && ours(dir) {
				if len(out) > 0 && out[len(out)-1] == "\n" {
					out = out[:len(out)-1]
				}
				i++
				continue
			}
		}
		out = append(out, lines[i])
	}
	return strings.Join(out, "")
}
