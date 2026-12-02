package main

// Kiro link: Kiro's hooks append one short line per event to a small file; this reads the new lines.
//
//	{"t":1762500000000,"type":"task-done"}
//
// Only the event kind and the time are ever written or read. No prompt, no reply, no file name, no path.
// There is no network port: the file is the whole interface, and the program only reads it.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var kiroKinds = map[string]bool{"prompt": true, "task-start": true, "task-done": true, "stop": true}

const (
	kiroMaxLine   = 200
	kiroMaxRead   = 64 << 10
	kiroMaxAgeMs  = 3600 * 1000
	kiroActiveMax = 10 * 60 * 1000 // a run with no "stop" for ten minutes is treated as over
)

type KiroEvent struct {
	Seq   int64  `json:"seq"`
	AgeMs int64  `json:"ageMs"`
	Type  string `json:"type"`
}

type KiroSnap struct {
	Active bool        `json:"active"`
	Events []KiroEvent `json:"events"`
}

type kiroLine struct {
	T    int64  `json:"t"`
	Type string `json:"type"`
}

// ParseKiroLine accepts one line of the event file, or says no. It is strict on purpose: a known kind, a time that is
// close to now, a short line.
func ParseKiroLine(line []byte, nowMs int64) (kiroLine, bool) {
	line = bytes.TrimSpace(line)
	if len(line) == 0 || len(line) > kiroMaxLine {
		return kiroLine{}, false
	}
	var l kiroLine
	if json.Unmarshal(line, &l) != nil {
		return kiroLine{}, false
	}
	if !kiroKinds[l.Type] || l.T < nowMs-kiroMaxAgeMs || l.T > nowMs+60000 {
		return kiroLine{}, false
	}
	return l, true
}

func DefaultKiroFeedPath() string {
	if v := os.Getenv("SPECTER_KIRO_FEED"); v != "" {
		return v
	}
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		d, err := os.UserCacheDir()
		if err != nil {
			return ""
		}
		dir = d
	}
	return filepath.Join(dir, "specterscope", "kiro-events.jsonl")
}

type kiroEv struct {
	seq int64
	t   int64
	typ string
}

type KiroFeed struct {
	path string
	now  func() time.Time

	mu       sync.Mutex
	offset   int64
	primed   bool
	seq      int64
	events   []kiroEv
	active   bool
	lastSeen int64
}

func NewKiroFeed(path string) *KiroFeed { return &KiroFeed{path: path, now: time.Now} }

// Poll reads whatever was appended since last time. The first call only notes where the file ends,
// so history from before the program started is never replayed.
func (k *KiroFeed) Poll() {
	if k.path == "" {
		return
	}
	f, err := os.Open(k.path)
	if err != nil {
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.primed {
		k.offset, k.primed = st.Size(), true
		return
	}
	if st.Size() < k.offset { // the file was cut down; start again from its top
		k.offset = 0
	}
	if st.Size() == k.offset {
		return
	}
	if _, err := f.Seek(k.offset, io.SeekStart); err != nil {
		return
	}
	buf, err := io.ReadAll(io.LimitReader(f, kiroMaxRead))
	if err != nil || len(buf) == 0 {
		return
	}
	end := bytes.LastIndexByte(buf, '\n')
	if end < 0 { // no complete line yet
		if len(buf) >= kiroMaxRead { // one endless line: skip it
			k.offset += int64(len(buf))
		}
		return
	}
	k.offset += int64(end + 1)
	nowMs := k.now().UnixMilli()
	for _, line := range bytes.Split(buf[:end], []byte{'\n'}) {
		if l, ok := ParseKiroLine(line, nowMs); ok {
			k.accept(l, nowMs)
		}
	}
}

func (k *KiroFeed) accept(l kiroLine, nowMs int64) {
	k.seq++
	k.events = append(k.events, kiroEv{seq: k.seq, t: l.T, typ: l.Type})
	if len(k.events) > 64 {
		k.events = k.events[len(k.events)-64:]
	}
	switch l.Type {
	case "prompt", "task-start":
		k.active = true
	case "stop":
		k.active = false
	}
	k.lastSeen = nowMs
}

// Snapshot is what the page may see: whether Kiro looks busy, and the last few events by kind and age.
func (k *KiroFeed) Snapshot() KiroSnap {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := k.now().UnixMilli()
	if k.active && now-k.lastSeen > kiroActiveMax {
		k.active = false
	}
	out := KiroSnap{Active: k.active, Events: []KiroEvent{}}
	for _, e := range k.events {
		if age := now - e.t; age < 20000 {
			if age < 0 {
				age = 0
			}
			out.Events = append(out.Events, KiroEvent{Seq: e.seq, AgeMs: age, Type: e.typ})
		}
	}
	return out
}

// Start polls twice a second until ctx is cancelled.
func (k *KiroFeed) Start(ctx context.Context) {
	go func() {
		k.Poll()
		t := time.NewTicker(500 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				k.Poll()
			}
		}
	}()
}
