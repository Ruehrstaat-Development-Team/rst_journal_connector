// Package paths knows where Elite Dangerous writes its journal.
package paths

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// JournalFilePattern matches journal file names (Journal.2024-03-10T120000.01.log). Their
// names sort in the order the game wrote them.
var JournalFilePattern = regexp.MustCompile(`^Journal\.\d{4}-\d{2}-\d{2}T\d{6}\.\d{2}\.log$`)

var (
	ErrNoJournalDir = errors.New("no Elite Dangerous journal folder found")
	// ErrUnknownInstall means a game file is neither in a Steam library nor in a Wine prefix,
	// so the journal folder can't be worked out from it.
	ErrUnknownInstall = errors.New("the game file is neither in a Steam library nor in a Wine prefix")
	// ErrNoJournals means a folder holds no journal files.
	ErrNoJournals = errors.New("no journal files in the folder")
)

// SteamAppID is Elite Dangerous on Steam. Proton keeps the game's Windows prefix under it.
const SteamAppID = "359320"

// savedGames is where the game writes its journal, relative to the Windows user folder.
const savedGames = "Saved Games/Frontier Developments/Elite Dangerous"

// protonUser is the Windows user Proton creates in every prefix.
const protonUser = "steamuser"

// Candidates lists where the journal usually is on this OS, most likely first.
func Candidates() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	switch runtime.GOOS {
	case "windows":
		return []string{filepath.Join(home, filepath.FromSlash(savedGames))}
	case "linux":
		roots := steamRoots(home)
		dirs := make([]string, len(roots))
		for i, root := range roots {
			dirs[i] = protonJournalDir(filepath.Join(root, "steamapps"))
		}
		return dirs
	}
	return nil
}

// DefaultJournalDir returns the first candidate folder that exists.
func DefaultJournalDir() (string, error) {
	for _, dir := range Candidates() {
		if isDir(dir) {
			return dir, nil
		}
	}
	return "", ErrNoJournalDir
}

// SteamGameFolders lists the "steamapps/common" folders of the usual Steam installs on Linux
// that exist, where Steam puts its games: a good place to start looking for the game.
func SteamGameFolders() []string {
	home, err := os.UserHomeDir()
	if err != nil || runtime.GOOS != "linux" {
		return nil
	}
	var found []string
	for _, root := range steamRoots(home) {
		if dir := filepath.Join(root, "steamapps", "common"); isDir(dir) {
			found = append(found, dir)
		}
	}
	return found
}

// ForGameFile works out the journal folder from a file of the game's installation, such as
// EDLaunch.exe. It knows the two layouts of the game on Linux:
//
//   - Steam with Proton: the game is in <library>/steamapps/common, and Proton keeps the
//     game's Windows user folder in the same library, under steamapps/compatdata/359320.
//   - A Wine prefix (Lutris, Bottles, the Frontier launcher): the game is somewhere under
//     <prefix>/drive_c, and the journal in <prefix>/drive_c/users/<user>/Saved Games.
//
// It returns ErrUnknownInstall for any other place. On Windows the journal does not depend
// on where the game is installed: use DefaultJournalDir there.
//
// When the layout is known but the folder does not exist (the game never ran there), it
// returns the folder where the journal would be along with ErrNoJournalDir.
func ForGameFile(file string) (string, error) {
	for dir := filepath.Clean(file); ; {
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrUnknownInstall
		}
		switch {
		case strings.EqualFold(filepath.Base(dir), "common") && strings.EqualFold(filepath.Base(parent), "steamapps"):
			return forSteamLibrary(parent)
		case strings.EqualFold(filepath.Base(dir), "drive_c"):
			return forWinePrefix(dir)
		}
		dir = parent
	}
}

// ForFolder returns the journal folder for a folder the user picked: the folder itself when
// it holds journal files, or the journal folder below it when a parent such as "Saved Games"
// or "Frontier Developments" was picked. It returns ErrNoJournals when there is none.
func ForFolder(dir string) (string, error) {
	dir = filepath.Clean(dir)
	for _, candidate := range []string{
		dir,
		filepath.Join(dir, "Elite Dangerous"),
		filepath.Join(dir, "Frontier Developments", "Elite Dangerous"),
		filepath.Join(dir, filepath.FromSlash(savedGames)),
	} {
		if HasJournals(candidate) {
			return candidate, nil
		}
	}
	return "", ErrNoJournals
}

// HasJournals reports whether dir holds at least one journal file.
func HasJournals(dir string) bool {
	files, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, file := range files {
		if !file.IsDir() && JournalFilePattern.MatchString(file.Name()) {
			return true
		}
	}
	return false
}

func forSteamLibrary(steamapps string) (string, error) {
	dir := protonJournalDir(steamapps)
	if isDir(dir) {
		return dir, nil
	}
	// Older Steam versions kept every prefix in the main Steam folder, whatever library the
	// game was in.
	if runtime.GOOS == "linux" {
		if found, err := DefaultJournalDir(); err == nil {
			return found, nil
		}
	}
	return dir, ErrNoJournalDir
}

func forWinePrefix(driveC string) (string, error) {
	users := filepath.Join(driveC, "users")
	entries, _ := os.ReadDir(users)
	var existing []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(users, entry.Name(), filepath.FromSlash(savedGames))
		if HasJournals(dir) {
			return dir, nil
		}
		if isDir(dir) {
			existing = append(existing, dir)
		}
	}
	if len(existing) > 0 {
		return existing[0], nil
	}

	// Wine names the Windows user after the Linux user; Proton always uses steamuser.
	user := os.Getenv("USER")
	if user == "" || strings.Contains(driveC, filepath.Join("compatdata", SteamAppID)) {
		user = protonUser
	}
	return filepath.Join(users, user, filepath.FromSlash(savedGames)), ErrNoJournalDir
}

func protonJournalDir(steamapps string) string {
	return filepath.Join(steamapps, "compatdata", SteamAppID, "pfx", "drive_c", "users", protonUser, filepath.FromSlash(savedGames))
}

// steamRoots lists the usual Steam installs on Linux: native, the ~/.steam link, Flatpak.
func steamRoots(home string) []string {
	return []string{
		filepath.Join(home, ".local", "share", "Steam"),
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
