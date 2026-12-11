package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// LogEntry is one line of an app's output, with the number that keeps its
// row in place as more lines come.
type LogEntry struct {
	Seq  uint64
	Text string
}

// LogBuffer keeps the last lines an app printed, publishes immutable
// snapshots for the view, and mirrors everything into a log file.
type LogBuffer struct {
	mu    sync.Mutex
	lines []LogEntry
	pub   []LogEntry
	ver   uint64
	seq   uint64
	dirty bool
	max   int

	partial string
	lastCR  bool
	rewrite bool

	file *os.File
	path string
}

func newLogBuffer(max int) *LogBuffer {
	if max < 100 {
		max = 2000
	}
	return &LogBuffer{max: max, lines: make([]LogEntry, 0, max)}
}

func (b *LogBuffer) SetMax(n int) {
	if n < 100 {
		n = 2000
	}
	b.mu.Lock()
	b.max = n
	if len(b.lines) > n {
		b.lines = append(b.lines[:0], b.lines[len(b.lines)-n:]...)
		b.dirty = true
	}
	b.mu.Unlock()
}

func (b *LogBuffer) SetFile(path string) {
	b.mu.Lock()
	if b.file != nil {
		_ = b.file.Close()
		b.file = nil
	}
	b.path = path
	b.mu.Unlock()
}

var logTime = time.Now

// Write takes the app's stdout and stderr, line by line. A line written
// without a line break (a progress bar) replaces itself as more comes.
func (b *LogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	text := stripANSI(b.partial + string(p))
	b.partial = ""
	for len(text) > 0 {
		idx := strings.IndexAny(text, "\r\n")
		if idx < 0 {
			b.emitLocked(text, true) // still being written
			break
		}
		c := text[idx]
		line := text[:idx]
		text = text[idx+1:]
		if c == '\r' {
			if len(text) > 0 && text[0] == '\n' {
				// \r\n is one line break.
				text = text[1:]
				if idx == 0 {
					continue
				}
				b.emitLocked(line, false)
				continue
			}
			if idx == 0 {
				// A carriage return to the start of the line: what follows
				// rewrites the line in progress.
				b.rewrite = true
				continue
			}
			b.emitLocked(line, true)
			continue
		}
		b.emitLocked(line, false)
	}
	b.dirty = true
	return len(p), nil
}

// emitLocked appends a line, or rewrites the previous one when both came
// from a carriage return (progress output).
func (b *LogBuffer) emitLocked(line string, fromCR bool) {
	if b.rewrite && len(b.lines) > 0 {
		fromCR = true
	}
	b.rewrite = false
	line = toUTF8(strings.TrimRight(line, "\r\n"))
	text := stamp(line)
	if b.lastCR && fromCR && len(b.lines) > 0 {
		b.lines[len(b.lines)-1].Text = text
		b.writeFileLocked(text)
	} else {
		b.seq++
		b.lines = append(b.lines, LogEntry{Seq: b.seq, Text: text})
		if len(b.lines) > b.max {
			b.lines = append(b.lines[:0], b.lines[len(b.lines)-b.max:]...)
		}
		b.writeFileLocked(text)
	}
	b.lastCR = fromCR
}

// toUTF8 decodes a line printed in the console's legacy code page: Python,
// cmd.exe, Java and most Windows programs write GBK (cp936) on a Chinese
// system when their output goes to a pipe, and the interface speaks UTF-8.
func toUTF8(line string) string {
	if utf8.ValidString(line) {
		return line
	}
	if hasUTF8Ideograph(line) {
		// Mostly UTF-8 that a split write cut short: keep what reads, drop
		// the broken bytes rather than re-reading them as GBK.
		return strings.ToValidUTF8(line, "�")
	}
	decoded, _, err := transform.String(simplifiedchinese.GBK.NewDecoder(), line)
	if err != nil || !utf8.ValidString(decoded) {
		return strings.ToValidUTF8(line, "�")
	}
	return decoded
}

// hasUTF8Ideograph reports whether the bytes hold a UTF-8 encoded CJK
// character, which GBK text never does.
func hasUTF8Ideograph(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		b := s[i]
		if b < 0xE4 || b > 0xE9 {
			continue
		}
		if s[i+1] >= 0x80 && s[i+1] <= 0xBF && s[i+2] >= 0x80 && s[i+2] <= 0xBF {
			return true
		}
	}
	return false
}

func stamp(line string) string {
	return logTime().Format("15:04:05") + "  " + line
}

// fileIsUTF8 reports whether the start of the file reads as UTF-8.
func fileIsUTF8(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return true
	}
	defer f.Close()
	buf := make([]byte, 8192)
	n, _ := f.Read(buf)
	if n == 0 {
		return true
	}
	head := buf[:n]
	// A multi-byte character may be cut at the end of the window.
	if i := strings.LastIndexByte(string(head), '\n'); i >= 0 {
		head = head[:i+1]
	}
	return utf8.Valid(head)
}

func (b *LogBuffer) writeFileLocked(text string) {
	if b.path == "" {
		return
	}
	if b.file == nil {
		if err := os.MkdirAll(filepath.Dir(b.path), 0o755); err != nil {
			return
		}
		if st, err := os.Stat(b.path); err == nil {
			switch {
			case st.Size() > 4<<20:
				_ = os.Rename(b.path, b.path+".1")
			case !fileIsUTF8(b.path):
				// A log from a build that did not decode the console code
				// page: keep it aside instead of mixing encodings.
				_ = os.Rename(b.path, b.path+".1")
			}
		}
		f, err := os.OpenFile(b.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return
		}
		b.file = f
	}
	_, _ = fmt.Fprintln(b.file, text)
}

// WriteLine adds a line RunDeck itself logged (start, stop, errors).
func (b *LogBuffer) WriteLine(line string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastCR = false
	b.seq++
	text := stamp(line)
	b.lines = append(b.lines, LogEntry{Seq: b.seq, Text: text})
	if len(b.lines) > b.max {
		b.lines = append(b.lines[:0], b.lines[len(b.lines)-b.max:]...)
	}
	b.dirty = true
	b.writeFileLocked(text)
}

// Snapshot returns the version and the lines, copying only when new output
// arrived since the last call.
func (b *LogBuffer) Snapshot() (uint64, []LogEntry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.dirty {
		b.pub = append([]LogEntry(nil), b.lines...)
		b.dirty = false
		b.ver++
	}
	return b.ver, b.pub
}

func (b *LogBuffer) Clear() {
	b.mu.Lock()
	b.lines = b.lines[:0]
	b.pub = nil
	b.partial = ""
	b.lastCR = false
	b.rewrite = false
	b.ver++
	b.dirty = false
	b.mu.Unlock()
}

func (b *LogBuffer) FilePath() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.path
}

func (b *LogBuffer) Close() {
	b.mu.Lock()
	if b.file != nil {
		_ = b.file.Close()
		b.file = nil
	}
	b.mu.Unlock()
}

// stripANSI removes terminal escape sequences (colors, cursor moves) that
// server frameworks print, which a text list can't render.
func stripANSI(s string) string {
	if !strings.ContainsRune(s, 0x1b) {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != 0x1b {
			out.WriteByte(c)
			continue
		}
		j := i + 1
		if j < len(s) && (s[j] == '[' || s[j] == '(' || s[j] == ')') {
			j++
			for j < len(s) {
				b := s[j]
				j++
				if b >= 0x40 && b <= 0x7e {
					break
				}
			}
			i = j - 1
			continue
		}
		i = j
	}
	return out.String()
}
