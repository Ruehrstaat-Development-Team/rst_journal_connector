package journal

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Ruehrstaat-Development-Team/rst_journal_connector/parsing/events"
)

const (
	firstFile  = "Journal.2026-12-07T100000.01.log"
	secondFile = "Journal.2026-12-07T120000.01.log"
)

func appendTo(t *testing.T, dir, name, text string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func next(t *testing.T, entries <-chan Entry) Entry {
	t.Helper()
	select {
	case entry, ok := <-entries:
		if !ok {
			t.Fatal("channel closed early")
		}
		return entry
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for a journal entry")
	}
	return Entry{}
}

func noEntry(t *testing.T, entries <-chan Entry) {
	t.Helper()
	select {
	case entry := <-entries:
		t.Fatalf("unexpected entry %s %s", entry.Event, entry.Raw)
	case <-time.After(150 * time.Millisecond):
	}
}

func TestWatchBackfillsThenFollows(t *testing.T) {
	dir := t.TempDir()
	appendTo(t, dir, "Journal.2026-12-06T080000.01.log", `{"timestamp":"2026-12-06T08:00:00Z","event":"Fileheader"}`+"\n")
	appendTo(t, dir, firstFile, `{"timestamp":"2026-12-07T10:00:00Z","event":"Fileheader","gameversion":"4.1"}`+"\n"+
		`{"timestamp":"2026-12-07T10:00:05Z","event":"Commander","FID":"F123","Name":"Tester"}`+"\n")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entries, err := Watch(ctx, Options{Dir: dir, PollInterval: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}

	// Only the newest file is read, from its start, as backfill.
	header := next(t, entries)
	if header.Event != "Fileheader" || header.File != firstFile || !header.Backfill || header.Seq != 1 {
		t.Fatalf("first entry = %+v", header)
	}
	commander := next(t, entries)
	if cmdr, ok := commander.Parsed.(events.CommanderEvent); !ok || cmdr.Name != "Tester" || !commander.Backfill {
		t.Fatalf("second entry = %+v", commander)
	}
	noEntry(t, entries)

	// A line written in two parts arrives once, complete, and is live.
	appendTo(t, dir, firstFile, `{"timestamp":"2026-12-07T10:01:00Z","event":"CarrierJumpRequest","CarrierID":3700000001,`)
	noEntry(t, entries)
	appendTo(t, dir, firstFile, `"SystemName":"Sol","Body":"Earth"}`+"\r\n")
	jump := next(t, entries)
	request, ok := jump.Parsed.(events.CarrierJumpRequestEvent)
	if !ok || request.CarrierID != 3700000001 || request.Body != "Earth" || jump.Backfill {
		t.Fatalf("jump entry = %+v", jump)
	}

	// Unknown events still come through, without a parsed struct.
	appendTo(t, dir, firstFile, `{"timestamp":"2026-12-07T10:02:00Z","event":"Music","MusicTrack":"Exploration"}`+"\n")
	music := next(t, entries)
	if music.Event != "Music" || music.Parsed != nil || music.ParseErr != nil {
		t.Fatalf("music entry = %+v", music)
	}

	// When the game starts a new file, the watcher moves on and reads it from the start.
	appendTo(t, dir, secondFile, `{"timestamp":"2026-12-07T12:00:00Z","event":"Fileheader"}`+"\n")
	header2 := next(t, entries)
	if header2.File != secondFile || header2.Backfill || header2.Offset == 0 {
		t.Fatalf("new file entry = %+v", header2)
	}

	cancel()
	for range entries {
	}
}

func TestWatchResumeMarksMissedLinesAsNew(t *testing.T) {
	dir := t.TempDir()
	first := `{"timestamp":"2026-12-07T10:00:00Z","event":"Fileheader"}` + "\n"
	appendTo(t, dir, firstFile, first+`{"timestamp":"2026-12-07T10:05:00Z","event":"CarrierJumpCancelled","CarrierID":1}`+"\n")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entries, err := Watch(ctx, Options{Dir: dir, Resume: &Position{File: firstFile, Offset: int64(len(first))}, PollInterval: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}

	if header := next(t, entries); !header.Backfill {
		t.Fatalf("line before the resume position should be backfill: %+v", header)
	}
	if cancelled := next(t, entries); cancelled.Backfill {
		t.Fatalf("line after the resume position should be new: %+v", cancelled)
	}
}

func TestWatchWaitsForTheFirstFileAndKeepsBrokenLines(t *testing.T) {
	dir := t.TempDir()

	ctx, cancel := context.WithCancel(context.Background())
	entries, err := Watch(ctx, Options{Dir: dir, PollInterval: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	noEntry(t, entries)

	appendTo(t, dir, firstFile, "not json\n")
	broken := next(t, entries)
	if broken.ParseErr == nil || broken.Backfill || string(broken.Raw) != `"not json"` {
		t.Fatalf("broken entry = %+v (raw %s)", broken, broken.Raw)
	}

	cancel()
	select {
	case _, ok := <-entries:
		if ok {
			t.Fatal("expected the channel to close")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("channel did not close after cancel")
	}
}

func TestWatchRejectsMissingFolder(t *testing.T) {
	if _, err := Watch(context.Background(), Options{Dir: filepath.Join(t.TempDir(), "missing")}); err == nil {
		t.Fatal("expected an error for a missing folder")
	}
}
