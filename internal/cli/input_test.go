package cli

import (
	"bufio"
	"bytes"
	"errors"
	"github.com/grahamhelton/atel/internal/model"
	"io"
	"strings"
	"testing"
)

func TestReadBounded(t *testing.T) {
	if raw, err := readBounded(strings.NewReader("12345"), 5, "event payload"); err != nil || string(raw) != "12345" {
		t.Fatalf("at limit: %q %v", raw, err)
	}
	if _, err := readBounded(strings.NewReader("123456"), 5, "event payload"); !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("over limit: %v", err)
	}
}

func TestNextStreamLineForwardsOversizedLineExactly(t *testing.T) {
	oversized := strings.Repeat("x", 100) + "\n"
	reader := bufio.NewReaderSize(strings.NewReader(oversized+"{\"ok\":true}\npartial"), 16)
	var forwarded bytes.Buffer
	line, tooLong, err := nextStreamLine(reader, 32, &forwarded)
	if err != nil || !tooLong || len(line) != 0 || forwarded.String() != oversized {
		t.Fatalf("oversized: line=%q tooLong=%v forwarded=%q err=%v", line, tooLong, forwarded.String(), err)
	}
	// Later lines are still readable after the oversized one is drained.
	line, tooLong, err = nextStreamLine(reader, 32, &forwarded)
	if err != nil || tooLong || string(line) != "{\"ok\":true}\n" {
		t.Fatalf("next line: %q %v %v", line, tooLong, err)
	}
	line, tooLong, err = nextStreamLine(reader, 32, &forwarded)
	if !errors.Is(err, io.EOF) || tooLong || string(line) != "partial" {
		t.Fatalf("final partial line: %q %v %v", line, tooLong, err)
	}
}

func TestRunKeepsArgvValuesOutOfLaunchEvent(t *testing.T) {
	root := t.TempDir()
	mustInvoke(t, root, "", "init")
	stream := "{\"type\":\"thread.started\",\"thread_id\":\"source-thread\"}\n"
	bin := launchHarness(t, "codex", stream)
	code, _, stderr := invoke(t, root, "", "run", "--", bin, "exec", "--json", "argv-secret-marker")
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr)
	}
	_, events := launchEvidence(t, root)
	if len(events) == 0 || events[0].Type != "capture.started" {
		t.Fatalf("missing launch event: %+v", events)
	}
	if strings.Contains(string(events[0].Payload), "argv-secret-marker") || !strings.Contains(string(events[0].Payload), `"command":["codex"]`) {
		t.Fatalf("argv values recorded: %s", events[0].Payload)
	}
}
