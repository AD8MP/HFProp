//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

func browserCandidates() []string {
	var c []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		c = append(c, filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`))
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		c = append(c, filepath.Join(base, `Google\Chrome\Application\chrome.exe`))
	}
	return c
}

func openUI(url string) {
	profile := filepath.Join(os.Getenv("LOCALAPPDATA"), "HFPropagation-AD8MP", "window")
	os.MkdirAll(profile, 0755)
	for _, b := range browserCandidates() {
		if _, err := os.Stat(b); err != nil {
			continue
		}
		cmd := exec.Command(b,
			"--app="+url,
			"--user-data-dir="+profile,
			"--window-size=1600,1000",
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-features=Translate",
		)
		if err := cmd.Start(); err != nil {
			continue
		}
		t0 := time.Now()
		cmd.Wait()
		if time.Since(t0) > 8*time.Second {
			// The app window was open and has been closed by the user.
			os.Exit(0)
		}
		// Handed off to an already-running instance: the heartbeat watchdog
		// will end the program when that window closes.
		return
	}
	// Fallback: default browser.
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func fatal(msg string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	mb := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString("HF Propagation - AD8MP")
	m, _ := syscall.UTF16PtrFromString(msg)
	mb.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
	os.Exit(1)
}
