// Package journal follows the Elite Dangerous journal while the game writes it.
package journal

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/Ruehrstaat-Development-Team/rst_journal_connector/parsing"
	"github.com/Ruehrstaat-Development-Team/rst_journal_connector/parsing/events"
	"github.com/Ruehrstaat-Development-Team/rst_journal_connector/paths"
	"github.com/fsnotify/fsnotify"
)

// Position is a place in the journal: a file name and the byte offset just after a line.
type Position struct {
	File   string `json:"file"`
	Offset int64  `json:"offset"`
}

// After reports whether p comes later in the journal than other.
func (p Position) After(other Position) bool {
	if p.File != other.File {
		return p.File > other.File
	}
	return p.Offset > other.Offset
}

// Entry is one journal line.
type Entry struct {
	Seq       uint64          // counts up from 1 for every entry of one Watch
	File      string          // journal file name, without the folder
	Offset    int64           // byte offset just after the line
	Event     string          // the "event" field
	Timestamp string          // the "timestamp" field
	Raw       json.RawMessage // the line as written
	Parsed    events.Event    // nil when no parser exists for the event or parsing failed
	ParseErr  error           // set when the line is not valid JSON or the parser failed
	// Backfill marks lines that were already in the journal when Watch started (and are not
	// after Options.Resume). They describe the past, not something that just happened.
	Backfill bool
}

// Position returns where the next line after this entry starts.
func (e Entry) Position() Position {
	return Position{File: e.File, Offset: e.Offset}
}

// Options configures Watch.
type Options struct {
	// Dir is the journal folder. Empty means paths.DefaultJournalDir().
	Dir string
	// Resume is the last position already handled in an earlier run. Lines after it count as
	// new even though they were written before Watch started.
	Resume *Position
	// PollInterval is how often the folder is checked besides file notifications, which some
	// file systems (network drives, Wine prefixes) do not deliver. Default one second.
	PollInterval time.Duration
}

// Watch reads the newest journal file from its start, then follows it and every newer file the
// game starts. The channel closes when ctx ends.
func Watch(ctx context.Context, opts Options) (<-chan Entry, error) {
	dir := opts.Dir
	if dir == "" {
		found, err := paths.DefaultJournalDir()
		if err != nil {
			return nil, err
		}
		dir = found
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("journal folder: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("journal folder %s is not a folder", dir)
	}

	interval := opts.PollInterval
	if interval <= 0 {
		interval = time.Second
	}

	w := &watcher{dir: dir, resume: opts.Resume}
	// Notifications only make the watcher react sooner; polling works without them.
	if notify, err := fsnotify.NewWatcher(); err == nil {
		if err := notify.Add(dir); err == nil {
			w.notify = notify
		} else {
			_ = notify.Close()
		}
	}

	out := make(chan Entry, 256)
	go w.run(ctx, out, interval)
	return out, nil
}

type watcher struct {
	dir    string
	resume *Position
	notify *fsnotify.Watcher

	file    string // current journal file name
	offset  int64  // where the next unread line starts
	live    bool   // past the initial read
	seq     uint64
	stopped bool
}

func (w *watcher) run(ctx context.Context, out chan<- Entry, interval time.Duration) {
	defer close(out)
	if w.notify != nil {
		defer w.notify.Close()
	}

	w.file = newestJournal(w.dir)
	w.poll(ctx, out)
	w.live = true

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var notifyEvents <-chan fsnotify.Event
	var notifyErrors <-chan error
	if w.notify != nil {
		notifyEvents = w.notify.Events
		notifyErrors = w.notify.Errors
	}

	for !w.stopped {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case _, ok := <-notifyEvents:
			if !ok {
				notifyEvents = nil
				continue
			}
		case _, ok := <-notifyErrors:
			if !ok {
				notifyErrors = nil
			}
			continue
		}
		w.poll(ctx, out)
	}
}

// poll reads what is new in the current file and moves on to newer files.
func (w *watcher) poll(ctx context.Context, out chan<- Entry) {
	for {
		if w.file != "" {
			w.readAvailable(ctx, out)
		}
		next := newestJournal(w.dir)
		if next == "" || next <= w.file {
			return
		}
		// The game started a new file. Whatever it adds to the old one later is lost, which
		// matches the game: it never writes to an old file again.
		w.file = next
		w.offset = 0
	}
}

func (w *watcher) readAvailable(ctx context.Context, out chan<- Entry) {
	f, err := os.Open(filepath.Join(w.dir, w.file))
	if err != nil {
		return
	}
	defer f.Close()

	if info, err := f.Stat(); err == nil && info.Size() < w.offset {
		w.offset = 0 // the file was replaced
	}
	if _, err := f.Seek(w.offset, io.SeekStart); err != nil {
		return
	}

	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			// A line without its newline is still being written: read it again next time.
			return
		}
		w.offset += int64(len(line))

		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		if !w.send(ctx, out, w.entry(line)) {
			return
		}
	}
}

func (w *watcher) entry(line []byte) Entry {
	w.seq++
	raw := make([]byte, len(line))
	copy(raw, line)

	entry := Entry{Seq: w.seq, File: w.file, Offset: w.offset}
	meta, parsed, err := parsing.Parse(raw)
	entry.Event = meta.Event
	entry.Timestamp = meta.Timestamp
	entry.Parsed = parsed
	entry.ParseErr = err
	if json.Valid(raw) {
		entry.Raw = raw
	} else {
		entry.Raw, _ = json.Marshal(string(raw))
	}

	entry.Backfill = !w.live && (w.resume == nil || !entry.Position().After(*w.resume))
	return entry
}

func (w *watcher) send(ctx context.Context, out chan<- Entry, entry Entry) bool {
	select {
	case out <- entry:
		return true
	case <-ctx.Done():
		w.stopped = true
		return false
	}
}

// newestJournal returns the name of the newest journal file in dir, or "".
func newestJournal(dir string) string {
	files, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		if !file.IsDir() && paths.JournalFilePattern.MatchString(file.Name()) {
			names = append(names, file.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return names[len(names)-1]
}
