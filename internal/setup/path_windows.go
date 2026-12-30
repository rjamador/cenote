package setup

import (
	"errors"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// forgetFolder undoes what install.ps1 does to make terminals find the program.
func forgetFolder(dir string) (cleaned []string, err error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return nil, err
	}
	defer key.Close()
	path, _, err := key.GetStringValue("Path") // it does not expand the variables in it
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	folders := strings.Split(path, ";")
	left := slices.DeleteFunc(slices.Clone(folders), func(f string) bool { return strings.EqualFold(f, dir) })
	if len(left) == len(folders) {
		return nil, nil
	}
	if err := key.SetExpandStringValue("Path", strings.Join(left, ";")); err != nil {
		return nil, err
	}
	return []string{"PATH"}, nil
}
