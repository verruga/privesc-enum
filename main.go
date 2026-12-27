package main

import (
	"fmt"
	"os"
	"path/filepath"
	"io/fs"
)

var gtfobinsSet= map[string]bool {
  "apt": true,
  "bash": true,
  "cat": true,
  "chmod": true,
  "chown": true,
  "curl": true,
  "docker": true,
  "env": true,
  "find": true,
  "git": true,
  "grep": true,
  "chroot": true,
  "file": true,
  "dpkg": true,
  "ffmpeg": true,
}

func main() {
	err := filepath.WalkDir("/", func(path string, d fs.DirEntry, err error) error {
		// cek error
		if err != nil {
			fmt.Println("Error:", err)
			return nil
		}
		// skip path /proc dan /sys
		if path == "/proc" || path == "/sys" || path == "/mnt" {
			return filepath.SkipDir
		}
		// jika ketemu directory, skip
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		// cek error
		if err != nil {
			fmt.Println("Error:", err)
			return err
		}
		// bandingkan file.Mode() dengan os.ModeSetuid
		if info.Mode() & os.ModeSetuid != 0 {
			basePath := filepath.Base(path)
			if gtfobinsSet[basePath] {
				fmt.Println("Found on gtfobins:", path)
			} else {
				fmt.Println("Not found on gtfobins:", path)
			}
		}
		return nil
	})
fmt.Println("Error:",err)
}