package inputs

import (
	"io/fs"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
)

var moment = time.Unix(1_700_000_000, 0)

func normalise(root string) error {
	var folders []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			folders = append(folders, path)
			return unix.Chmod(path, 0o755)
		}
		if entry.Type()&fs.ModeSymlink == 0 {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			mode := uint32(0o644)
			if info.Mode()&0o100 != 0 {
				mode = 0o755
			}
			if err := unix.Chmod(path, mode); err != nil {
				return err
			}
		}
		return stamp(path)
	})
	if err != nil {
		return err
	}
	for _, folder := range folders {
		if err := stamp(folder); err != nil {
			return err
		}
	}
	return nil
}

func stamp(path string) error {
	when := unix.NsecToTimespec(moment.UnixNano())
	return unix.UtimesNanoAt(unix.AT_FDCWD, path, []unix.Timespec{when, when}, unix.AT_SYMLINK_NOFOLLOW)
}
