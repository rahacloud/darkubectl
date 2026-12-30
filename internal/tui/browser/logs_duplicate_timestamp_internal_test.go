package browser

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/rahacloud/darkubectl/internal/client"
)

func TestLogsDropApplicationTimestampRepeatedFromPlatform(t *testing.T) {
	t.Parallel()
	entry := client.LogEntry{
		Timestamp: "2026-11-20T12:54:02.115Z",
		Text:      "2026-11-20 12:54:02,115 INFO sync.util :: FINISHED",
	}
	m := &browser{width: 160, height: 40, logUTC: true, logEntries: []client.LogEntry{entry}}
	lines := m.appendLogEntryLines(nil)
	if len(lines) != 1 {
		t.Fatalf("lines = %q, want one line", lines)
	}
	got := ansi.Strip(lines[0])
	if strings.Count(got, "2026-11-20 12:54:02") != 1 {
		t.Fatalf("log line = %q, want the timestamp once", got)
	}
	if !strings.Contains(got, "INFO sync.util :: FINISHED") {
		t.Fatalf("log line = %q, want the message kept", got)
	}

	clip := logClipboardText([]client.LogEntry{entry}, true)
	if strings.Count(clip, "2026-11-20 12:54:02") != 1 {
		t.Fatalf("clipboard text = %q, want the timestamp once", clip)
	}
}

func TestLogsKeepApplicationTimestampFromAnotherSecond(t *testing.T) {
	t.Parallel()
	entry := client.LogEntry{
		Timestamp: "2026-11-20T12:54:02.115Z",
		Text:      "2026-11-20 12:50:00,000 INFO earlier event",
	}
	m := &browser{width: 160, height: 40, logUTC: true, logEntries: []client.LogEntry{entry}}
	lines := m.appendLogEntryLines(nil)
	if len(lines) != 1 {
		t.Fatalf("lines = %q, want one line", lines)
	}
	got := ansi.Strip(lines[0])
	if !strings.Contains(got, "2026-11-20 12:54:02") || !strings.Contains(got, "2026-11-20 12:50:00,000 INFO earlier event") {
		t.Fatalf("log line = %q, want both timestamps kept", got)
	}
}

func TestLogsDropZonedApplicationTimestampOfSameInstant(t *testing.T) {
	t.Parallel()
	entry := client.LogEntry{
		Timestamp: "2026-11-20T12:54:02.115Z",
		Text:      "2026-11-20T14:54:02.115+02:00 INFO zoned",
	}
	clip := logClipboardText([]client.LogEntry{entry}, true)
	if strings.Contains(clip, "14:54:02") || !strings.Contains(clip, "INFO zoned") {
		t.Fatalf("clipboard text = %q, want the repeated zoned timestamp dropped", clip)
	}
}

// The test replaces time.Local, so it must not run in parallel.
//
//nolint:paralleltest // See above.
func TestLogsDropUnzonedApplicationTimestampInEitherZone(t *testing.T) {
	previous := time.Local                              //nolint:gosmopolitan // The pane displays local time.
	time.Local = time.FixedZone("+0330", 3*60*60+30*60) //nolint:gosmopolitan // As above.
	t.Cleanup(func() { time.Local = previous })         //nolint:gosmopolitan // As above.
	for _, text := range []string{
		"2026-11-20 12:54:02,115 INFO finished", // written in UTC
		"2026-11-20 16:24:02,115 INFO finished", // written in local time
	} {
		for _, utc := range []bool{false, true} {
			entry := client.LogEntry{Timestamp: "2026-11-20T12:54:02.115Z", Text: text}
			want := formatLogTimestamp(entry.Timestamp, utc) + "  INFO finished"
			if got := logClipboardText([]client.LogEntry{entry}, utc); got != want {
				t.Errorf("clipboard text (utc=%t) = %q, want %q", utc, got, want)
			}
			m := &browser{width: 160, height: 40, logUTC: utc, logEntries: []client.LogEntry{entry}}
			if got := ansi.Strip(strings.Join(m.appendLogEntryLines(nil), "\n")); got != want {
				t.Errorf("log line (utc=%t) = %q, want %q", utc, got, want)
			}
		}
	}
}

func TestLogsKeepPlainFormatAfterDroppedTimestamp(t *testing.T) {
	t.Parallel()
	for _, message := range []string{
		"level=info msg=hi host=a time=x",
		`{"level":"info","msg":"hi","a":1}`,
	} {
		entry := client.LogEntry{Timestamp: "2026-11-20T12:54:02.115Z", Text: "2026-11-20 12:54:02,115 " + message}
		want := "2026-11-20 12:54:02.115Z  " + message
		if got := logClipboardText([]client.LogEntry{entry}, true); got != want {
			t.Errorf("clipboard text = %q, want %q", got, want)
		}
		m := &browser{width: 160, height: 40, logUTC: true, logEntries: []client.LogEntry{entry}}
		if got, count := len(m.appendLogEntryLines(nil)), logEntryLineCount(entry.Text); got != count {
			t.Errorf("%q takes %d rows, but the scroll position counts %d", message, got, count)
		}
	}
}
