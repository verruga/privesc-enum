package main

import (
	"fmt"
	"os"
	"path/filepath"
	"io/fs"
)

func main() {
	err := filepath.WalkDir("/usr/bin", func(path string, d fs.DirEntry, err error) error {
		// cek error
		if err != nil {
			fmt.Println("Error:", err)
		}
		// skip path /proc dan /sys
		if path == "/proc" || path == "/sys" {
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
		}
		// bandingkan file.Mode() dengan os.ModeSetuid
		if info.Mode() & os.ModeSetuid != 0 {
			fmt.Println("File dengan setuid ditemukan:", path)
		}
		return nil
	})
fmt.Println("Error:",err)
}