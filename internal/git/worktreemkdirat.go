package git

import (
	"errors"
	"io/fs"
	"path/filepath"
	"syscall"
)

// asParentMkdirat rewrites a failed mkdir of the Windows parent step as `mkdirat
// <name>: <OS error>`, where <name> is the last name of the folder. A denied
// `.claude` reads "mkdirat .claude: Access is denied." (87375cc7 and 13047a51,
// measured on Windows). Other OS errors take the same shape (not measured). A file
// in the path keeps its `mkdir <path>` text (not measured). Only the Windows maker
// calls it. Linux and macOS build their own texts.
func asParentMkdirat(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) && pe.Op == "mkdir" && !errors.Is(pe.Err, syscall.ENOTDIR) {
		return &fs.PathError{Op: "mkdirat", Path: filepath.Base(pe.Path), Err: pe.Err}
	}
	return err
}
