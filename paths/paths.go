// Package paths knows where Elite Dangerous writes its journal.
package paths

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

// JournalFilePattern matches journal file names (Journal.2024-03-10T120000.01.log). Their
// names sort in the order the game wrote them.
var JournalFilePattern = regexp.MustCompile(`^Journal\.\d{4}-\d{2}-\d{2}T\d{6}\.\d{2}\.log$`)

var ErrNoJournalDir = errors.New("no Elite Dangerous journal folder found")

const proton = "steamapps/compatdata/359320/pfx/drive_c/users/steamuser/Saved Games/Frontier Developments/Elite Dangerous"

// Candidates lists where the journal usually is on this OS, most likely first.
func Candidates() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	switch runtime.GOOS {
	case "windows":
		return []string{filepath.Join(home, "Saved Games", "Frontier Developments", "Elite Dangerous")}
	case "linux":
		return []string{
			filepath.Join(home, ".local", "share", "Steam", filepath.FromSlash(proton)),
			filepath.Join(home, ".steam", "steam", filepath.FromSlash(proton)),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam", filepath.FromSlash(proton)),
		}
	}
	return nil
}

// DefaultJournalDir returns the first candidate folder that exists.
func DefaultJournalDir() (string, error) {
	for _, dir := range Candidates() {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return "", ErrNoJournalDir
}
