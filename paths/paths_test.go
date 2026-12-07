package paths

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const journalName = "Journal.2026-12-07T100000.01.log"

func mkdir(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func touch(t *testing.T, parts ...string) string {
	t.Helper()
	file := filepath.Join(parts...)
	mkdir(t, filepath.Dir(file))
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

// isolate points the home folder somewhere empty, so the usual Steam folders of the machine
// running the tests don't count.
func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
}

func TestForGameFileSteamLibrary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Proton layout")
	}
	isolate(t)
	library := filepath.Join(t.TempDir(), "SteamLibrary")
	journal := mkdir(t, library, "steamapps", "compatdata", "359320", "pfx", "drive_c", "users", "steamuser", "Saved Games", "Frontier Developments", "Elite Dangerous")

	for _, file := range []string{
		touch(t, library, "steamapps", "common", "Elite Dangerous", "EDLaunch.exe"),
		touch(t, library, "steamapps", "common", "Elite Dangerous", "Products", "elite-dangerous-odyssey-64", "EliteDangerous64.exe"),
	} {
		got, err := ForGameFile(file)
		if err != nil || got != journal {
			t.Fatalf("ForGameFile(%s) = %q, %v; want %q", file, got, err, journal)
		}
	}
}

func TestForGameFileSteamLibraryNeverStarted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Proton layout")
	}
	isolate(t)
	library := t.TempDir()
	exe := touch(t, library, "steamapps", "common", "Elite Dangerous", "EDLaunch.exe")

	got, err := ForGameFile(exe)
	want := filepath.Join(library, "steamapps", "compatdata", "359320", "pfx", "drive_c", "users", "steamuser", "Saved Games", "Frontier Developments", "Elite Dangerous")
	if !errors.Is(err, ErrNoJournalDir) || got != want {
		t.Fatalf("ForGameFile = %q, %v; want %q, ErrNoJournalDir", got, err, want)
	}
}

func TestForGameFileSteamPrefixInMainFolder(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux Steam folders")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	main := mkdir(t, home, ".local", "share", "Steam", "steamapps", "compatdata", "359320", "pfx", "drive_c", "users", "steamuser", "Saved Games", "Frontier Developments", "Elite Dangerous")
	exe := touch(t, t.TempDir(), "steamapps", "common", "Elite Dangerous", "EDLaunch.exe")

	got, err := ForGameFile(exe)
	if err != nil || got != main {
		t.Fatalf("ForGameFile = %q, %v; want the main Steam folder %q", got, err, main)
	}
}

func TestForGameFileWinePrefix(t *testing.T) {
	isolate(t)
	prefix := t.TempDir()
	mkdir(t, prefix, "drive_c", "users", "Public")
	empty := mkdir(t, prefix, "drive_c", "users", "alice", "Saved Games", "Frontier Developments", "Elite Dangerous")
	exe := touch(t, prefix, "drive_c", "Program Files (x86)", "Frontier", "EDLaunch", "EDLaunch.exe")

	got, err := ForGameFile(exe)
	if err != nil || got != empty {
		t.Fatalf("ForGameFile = %q, %v; want %q", got, err, empty)
	}

	// The folder with journal files wins over an empty one.
	used := mkdir(t, prefix, "drive_c", "users", "bob", "Saved Games", "Frontier Developments", "Elite Dangerous")
	touch(t, used, journalName)
	if got, err := ForGameFile(exe); err != nil || got != used {
		t.Fatalf("ForGameFile = %q, %v; want %q", got, err, used)
	}
}

func TestForGameFileUnknownInstall(t *testing.T) {
	isolate(t)
	exe := touch(t, t.TempDir(), "Games", "Heroic", "EliteDangerous", "EDLaunch.exe")
	if got, err := ForGameFile(exe); !errors.Is(err, ErrUnknownInstall) || got != "" {
		t.Fatalf("ForGameFile = %q, %v; want ErrUnknownInstall", got, err)
	}
}

func TestForFolder(t *testing.T) {
	savedGames := t.TempDir()
	journal := mkdir(t, savedGames, "Frontier Developments", "Elite Dangerous")
	touch(t, journal, journalName)

	for _, picked := range []string{journal, filepath.Dir(journal), savedGames} {
		if got, err := ForFolder(picked); err != nil || got != journal {
			t.Fatalf("ForFolder(%s) = %q, %v; want %q", picked, got, err, journal)
		}
	}

	if _, err := ForFolder(t.TempDir()); !errors.Is(err, ErrNoJournals) {
		t.Fatalf("empty folder: err = %v, want ErrNoJournals", err)
	}

	// Other files don't count as a journal.
	other := t.TempDir()
	touch(t, other, "Status.json")
	touch(t, other, "Journal.log")
	if _, err := ForFolder(other); !errors.Is(err, ErrNoJournals) {
		t.Fatalf("folder without journal files: err = %v, want ErrNoJournals", err)
	}
}
