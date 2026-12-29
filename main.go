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

// interface untuk check
type Check interface {
	Name() string
	Run() ([]Finding, error)
}

// struct untuk check SUID
type SuidCheck struct {}

// struct untuk menyimpan hasil temuan beserta tipe datanya
type Finding struct {
	Check string
	Severity string
	Path string
	Detail string
}

func (s SuidCheck) Name() string {
	return "SUID Check"
}

func (s SuidCheck) Run() ([]Finding, error) {
	var findings []Finding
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
				return nil
			}
			// bandingkan file.Mode() dengan os.ModeSetuid
			if info.Mode() & os.ModeSetuid != 0 {
				basePath := filepath.Base(path)
				if gtfobinsSet[basePath] {
					findings = append(findings, Finding{
						Check: "suid",
						Severity: "High",
						Path: path,
						Detail: fmt.Sprintf("File %s memiliki bit SUID dan ditemukan pada gtfobins", path),
					})
				} else {
					findings = append(findings, Finding{
						Check: "suid",
						Severity: "Low",
						Path: path,
						Detail: fmt.Sprintf("File %s memiliki bit SUID", path),
					})
				}
			}
			return nil
		})
	return findings, err
}

func main() {
	// deklarasi slice untuk menyimpan semua check yang akan dijalankan
	checks := []Check{SuidCheck{}}

	//deklarasi slice untuk menyimpan semua temuan
	var allFindings []Finding

	//loop untuk menjalankan semua check
	for _, check := range checks {
		fmt.Println("Sedang menjalankan check: ", check.Name())
		findings, err := check.Run()
		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}
		allFindings = append(allFindings, findings...)
	}

	//loop untuk menampilkan semua temuan
	for _, f := range allFindings {
		fmt.Printf("Check: %s, Severity: %s, Path: %s, Detail: %s\n", f.Check, f.Severity, f.Path, f.Detail)
	}

}