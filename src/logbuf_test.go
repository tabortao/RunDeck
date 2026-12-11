package main

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func bufferTexts(b *LogBuffer) []string {
	_, entries := b.Snapshot()
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = strings.SplitN(e.Text, "  ", 2)[1]
	}
	return out
}

func TestLogBufferLines(t *testing.T) {
	b := newLogBuffer(100)
	b.Write([]byte("first line\nsecond\r\nthird"))
	got := bufferTexts(b)
	want := []string{"first line", "second", "third"}
	if len(got) != len(want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestLogBufferProgressRewrites(t *testing.T) {
	b := newLogBuffer(100)
	b.Write([]byte("downloading\n"))
	b.Write([]byte("\r 10%"))
	b.Write([]byte("\r 45%"))
	b.Write([]byte("\r100%\n"))
	b.Write([]byte("done\n"))

	got := bufferTexts(b)
	want := []string{"downloading", "100%", "done"}
	if len(got) != len(want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestLogBufferStripsANSI(t *testing.T) {
	b := newLogBuffer(100)
	b.Write([]byte("\x1b[36m[api]\x1b[0m listening on :8080\n"))
	if got := bufferTexts(b)[0]; got != "[api] listening on :8080" {
		t.Fatalf("line = %q", got)
	}
}

func TestLogBufferCapsLines(t *testing.T) {
	b := newLogBuffer(100)
	for i := 0; i < 500; i++ {
		b.WriteLine("x")
	}
	_, entries := b.Snapshot()
	if len(entries) != 100 {
		t.Fatalf("kept %d lines, want 100", len(entries))
	}
}

func TestLogBufferSnapshotVersion(t *testing.T) {
	b := newLogBuffer(100)
	v1, _ := b.Snapshot()
	v2, _ := b.Snapshot()
	if v1 != v2 {
		t.Fatalf("version moved without new output: %d then %d", v1, v2)
	}
	b.WriteLine("hello")
	v3, _ := b.Snapshot()
	if v3 == v2 {
		t.Fatal("version did not move after a new line")
	}
}

func TestLogBufferSeqIsUnique(t *testing.T) {
	b := newLogBuffer(100)
	for i := 0; i < 130; i++ {
		b.WriteLine("x")
	}
	_, entries := b.Snapshot()
	seen := map[uint64]bool{}
	var prev uint64
	for _, e := range entries {
		if seen[e.Seq] {
			t.Fatalf("duplicate sequence number %d", e.Seq)
		}
		seen[e.Seq] = true
		if e.Seq <= prev {
			t.Fatalf("sequence went backwards: %d after %d", e.Seq, prev)
		}
		prev = e.Seq
	}
	if len(entries) != 100 {
		t.Fatalf("kept %d lines, want 100", len(entries))
	}
}

func TestLogTimeStamp(t *testing.T) {
	saved := logTime
	defer func() { logTime = saved }()
	logTime = func() time.Time { return time.Date(2026, 12, 10, 9, 5, 7, 0, time.Local) }
	b := newLogBuffer(10)
	b.WriteLine("hello")
	_, entries := b.Snapshot()
	if !strings.HasPrefix(entries[0].Text, "09:05:07  hello") {
		t.Fatalf("stamped = %q", entries[0].Text)
	}
}

// Windows programs print the console code page (GBK here) when their output
// goes to a pipe; the log shows it as Chinese instead of mojibake.
func TestLogBufferGBK(t *testing.T) {
	gbk, _, err := transform.String(simplifiedchinese.GBK.NewEncoder(), "已同步 34 个报告类型配置\n服务启动完成")
	if err != nil {
		t.Fatal(err)
	}
	b := newLogBuffer(100)
	b.Write([]byte(gbk))
	got := bufferTexts(b)
	if len(got) != 2 || got[0] != "已同步 34 个报告类型配置" || got[1] != "服务启动完成" {
		t.Fatalf("lines = %q", got)
	}
}

func TestLogBufferKeepsUTF8(t *testing.T) {
	b := newLogBuffer(100)
	b.Write([]byte("中文日志 ok\n"))
	if got := bufferTexts(b)[0]; got != "中文日志 ok" {
		t.Fatalf("line = %q", got)
	}
}

// A UTF-8 line whose tail was cut mid-character keeps its Chinese.
func TestLogBufferBrokenTailKeepsChinese(t *testing.T) {
	b := newLogBuffer(100)
	b.Write([]byte("加载 128 份报告模板"[:len("加载 128 份报告模板")-1] + "\n"))
	got := bufferTexts(b)[0]
	if !strings.Contains(got, "加载 128 份报告模") || strings.Contains(got, "锟") {
		t.Fatalf("line = %q", got)
	}
}
