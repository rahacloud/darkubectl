package browser

import (
	"strings"
	"testing"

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
