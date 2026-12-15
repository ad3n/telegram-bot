package bot

import (
	"strings"
	"testing"
)

func TestEscapeMarkdownBlocksMatchScalar(t *testing.T) {
	suffix := strings.Repeat("plain ASCII, safe? ", 5)
	for _, escape := range []func(string) string{EscapeMarkdown, EscapeMarkdownUnescaped} {
		for pos := range 33 {
			prefix := strings.Repeat("a", pos)
			for i := range 256 {
				tail := string([]byte{byte(i)}) + `\\!_*界🙂`
				want := prefix + escape(tail) + suffix
				if got := escape(prefix + tail + suffix); got != want {
					t.Fatalf("byte %#02x at position %d: got %q, want %q", i, pos, got, want)
				}
			}
		}
	}
}

func TestEscapeMarkdownBlocksNoAllocation(t *testing.T) {
	for _, input := range []string{
		strings.Repeat("a", 63),
		strings.Repeat("a", 64),
		strings.Repeat("plain ASCII, safe? ", 64),
	} {
		for _, escape := range []func(string) string{EscapeMarkdown, EscapeMarkdownUnescaped} {
			if allocs := testing.AllocsPerRun(100, func() { benchmarkString = escape(input) }); allocs != 0 {
				t.Fatalf("%d-byte ASCII input: %v allocations", len(input), allocs)
			}
		}
	}
}

func BenchmarkEscapeMarkdownBlocks(b *testing.B) {
	for _, tc := range []struct {
		preserve    bool
		name, input string
	}{
		{false, "short", "hello world telegram bot"},
		{false, "64-byte", strings.Repeat("hello world 123 ", 4)},
		{false, "ascii-with-punctuation", strings.Repeat("hello, world: 42; good? ", 8)},
		{false, "telegram-size", strings.Repeat("hello world 123 ", 256)},
		{false, "late-markup", strings.Repeat("hello world 123 ", 16) + "!"},
		{false, "early-markup", "!" + strings.Repeat("hello world 123 ", 16)},
		{false, "dense-markup", strings.Repeat("hello _world_ 123! ", 16)},
		{false, "unicode", strings.Repeat("こんにちは世界🙂 ", 16)},
		{false, "invalid-utf8", strings.Repeat("hello world 123 ", 16) + "\xff!"},
		{true, "preserved-escapes", strings.Repeat("hello world 123 ", 16) + `\! _test_`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchmarkString = escapeMarkdown(tc.input, tc.preserve)
			}
		})
	}
}
