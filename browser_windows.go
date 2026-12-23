//go:build windows

package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const createNoWindow = 0x08000000

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

// openBrowser shows the UI in an Edge (or Chrome) app window with its own
// profile. If wait is true and the window process stays alive, it blocks until
// the window is closed and returns true. Otherwise it returns false. started, if
// set, receives the window process.
func openBrowser(url, dataDir string, wait bool, started func(*os.Process)) bool {
	var candidates []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		candidates = append(candidates,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
		)
	}
	for _, exe := range candidates {
		if _, err := os.Stat(exe); err != nil {
			continue
		}
		cmd := exec.Command(exe,
			"--app="+url,
			"--user-data-dir="+filepath.Join(dataDir, "browser"),
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-background-mode",
			"--window-size=1280,860",
			"--autoplay-policy=no-user-gesture-required",
			// Expose real host ICE candidates so USB/LAN connections are direct.
			"--disable-features=WebRtcHideLocalIpsWithMdns",
		)
		if err := cmd.Start(); err != nil {
			log.Printf("browser start: %v", err)
			continue
		}
		if !wait {
			return false
		}
		if started != nil {
			started(cmd.Process)
		}
		start := time.Now()
		_ = cmd.Wait()
		// A quick exit means the launch was handed off to an existing process.
		return time.Since(start) > 3*time.Second
	}
	// Fallback: default browser.
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	_ = cmd.Start()
	return false
}

func fatal(text string) {
	log.Print(text)
	user32 := syscall.NewLazyDLL("user32.dll")
	box := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("iOS Screen Share")
	box.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
	os.Exit(1)
}
