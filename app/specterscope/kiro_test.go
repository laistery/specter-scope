package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func line(t int64, typ string) string {
	return `{"t":` + itoa(t) + `,"type":"` + typ + `"}` + "\n"
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func TestParseKiroLine(t *testing.T) {
	now := int64(1_800_000_000_000)
	good := []string{`{"t":1800000000000,"type":"stop"}`, `{"t":1799999999000,"type":"task-done"}`, ` {"t":1800000001000,"type":"prompt"} `}
	for _, g := range good {
		if _, ok := ParseKiroLine([]byte(g), now); !ok {
			t.Fatalf("refused %q", g)
		}
	}
	bad := []string{
		``, `nope`, `[]`, `{"t":1800000000000}`, `{"type":"stop"}`,
		`{"t":1800000000000,"type":"rm -rf"}`, `{"t":1800000000000,"type":"__proto__"}`, `{"t":1800000000000,"type":"Stop"}`,
		`{"t":1700000000000,"type":"stop"}`,                                             // far too old
		`{"t":1900000000000,"type":"stop"}`,                                             // in the future
		`{"t":"1800000000000","type":"stop"}`,                                           // wrong type for t
		`{"t":1800000000000,"type":"stop","prompt":"` + strings.Repeat("x", 300) + `"}`, // too long
	}
	for _, b := range bad {
		if _, ok := ParseKiroLine([]byte(b), now); ok {
			t.Fatalf("accepted %q", b)
		}
	}
}

func TestKiroFeed_ReadsOnlyNewLinesAndOnlyWholeLines(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.jsonl")
	clock := time.Unix(1_800_000_000, 0)
	nowMs := clock.UnixMilli()
	os.WriteFile(p, []byte(line(nowMs-5000, "task-done")), 0o600) // history from before start
	k := NewKiroFeed(p)
	k.now = func() time.Time { return clock }

	k.Poll()
	if s := k.Snapshot(); len(s.Events) != 0 {
		t.Fatalf("history was replayed: %+v", s)
	}

	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString(line(nowMs-200, "prompt"))
	f.WriteString(`{"t":` + itoa(nowMs-100) + `,"type":"ta`) // half a line
	f.Close()
	k.Poll()
	s := k.Snapshot()
	if len(s.Events) != 1 || s.Events[0].Type != "prompt" || !s.Active {
		t.Fatalf("after one whole line: %+v", s)
	}

	f, _ = os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString(`sk-done"}` + "\n")
	f.WriteString("garbage line\n")
	f.WriteString(line(nowMs-50, "stop"))
	f.Close()
	k.Poll()
	s = k.Snapshot()
	if len(s.Events) != 3 || s.Events[1].Type != "task-done" || s.Events[2].Type != "stop" || s.Active {
		t.Fatalf("after the rest: %+v", s)
	}
	if s.Events[0].Seq >= s.Events[1].Seq || s.Events[1].Seq >= s.Events[2].Seq {
		t.Fatalf("sequence not increasing: %+v", s.Events)
	}
}

func TestKiroFeed_TruncatedFileStartsOver(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.jsonl")
	clock := time.Unix(1_800_000_000, 0)
	nowMs := clock.UnixMilli()
	os.WriteFile(p, []byte(strings.Repeat(line(nowMs-9000, "stop"), 5)), 0o600)
	k := NewKiroFeed(p)
	k.now = func() time.Time { return clock }
	k.Poll()
	os.WriteFile(p, []byte(line(nowMs-100, "task-done")), 0o600) // shorter than before: the writer cut it down
	k.Poll()
	if s := k.Snapshot(); len(s.Events) != 1 || s.Events[0].Type != "task-done" {
		t.Fatalf("after truncation: %+v", s)
	}
}

func TestKiroFeed_BusyFlagExpires(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.jsonl")
	clock := time.Unix(1_800_000_000, 0)
	k := NewKiroFeed(p)
	k.now = func() time.Time { return clock }
	os.WriteFile(p, nil, 0o600)
	k.Poll()
	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString(line(clock.UnixMilli(), "prompt"))
	f.Close()
	k.Poll()
	if !k.Snapshot().Active {
		t.Fatal("prompt should make Kiro busy")
	}
	clock = clock.Add(11 * time.Minute)
	if k.Snapshot().Active {
		t.Fatal("a run with no stop for ten minutes should be treated as over")
	}
}

func TestKiroFeed_MissingFileAndEmptyPathAreFine(t *testing.T) {
	k := NewKiroFeed(filepath.Join(t.TempDir(), "nothing.jsonl"))
	k.Poll()
	NewKiroFeed("").Poll()
	if s := k.Snapshot(); s.Active || s.Events == nil || len(s.Events) != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestKiroFeed_OneEndlessLineIsSkipped(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.jsonl")
	k := NewKiroFeed(p)
	os.WriteFile(p, nil, 0o600)
	k.Poll()
	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString(strings.Repeat("x", kiroMaxRead+10))
	f.Close()
	k.Poll()
	k.Poll()
	f, _ = os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString("\n" + line(k.now().UnixMilli(), "stop"))
	f.Close()
	k.Poll()
	// it must not get stuck forever on the endless line; at worst it loses that one line
	_ = k.Snapshot()
}
