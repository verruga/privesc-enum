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

// struct untuk check cron
type CronCheck struct {
	Paths []string
}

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

func (c CronCheck) Name() string {
	return "Cron Check"
}

func (c CronCheck) Run() ([]Finding, error) {
	// deklarasi slice untuk menyimpan semua temuan
	var findings []Finding

	// loop untuk mengecek setiap path yang diberikan
	for _, path := range c.Paths {
		// cek apakah path ada dan bisa diakses
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		// cek apakah path adalah directory
		if info.IsDir() {
			// cek apakah directory writable oleh other
			if info.Mode().Perm() & 0002 != 0 {
				findings = append(findings, Finding{
					Check: "Cron",
					Severity: "High",
					Path: path,
					Detail: fmt.Sprintf("Directory %s writable oleh other", path),
				})
			}
			// jika directory writable oleh other, cek semua file di dalamnya
			entries, err := os.ReadDir(path)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				fullPath := filepath.Join(path, entry.Name())
				fileInfo, err := os.Stat(fullPath)
				if err != nil {
					continue
				}
				if fileInfo.Mode().Perm() & 0002 != 0 {
					findings = append(findings, Finding{
						Check: "Cron",
						Severity: "High",
						Path: fullPath,
						Detail: fmt.Sprintf("File %s writable oleh other", fullPath),
					})
				}
			}
		} else {
			if info.Mode().Perm() & 0002 != 0 {
				findings = append(findings, Finding{
					Check: "Cron",
					Severity: "High",
					Path: path,
					Detail: fmt.Sprintf("File %s writable oleh other", path),
				})
			}
		}
	}
	return findings, nil
}

func main() {
	// deklarasi slice untuk menyimpan semua check yang akan dijalankan
	checks := []Check{
		SuidCheck{},
		CronCheck{
			Paths: []string{
				"/etc/crontab",
				"/etc/cron.d",
				"/etc/cron.daily",
				"/etc/cron.hourly",
				"/etc/cron.weekly",
				"/etc/cron.monthly",
			},
		},
	}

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