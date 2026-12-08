package api

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestJSTimeFormat(t *testing.T) {
	cases := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 12, 8, 7, 2, 20, 882000000, time.UTC), `"2026-12-08T07:02:20.882Z"`},
		{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), `"2026-01-01T00:00:00.000Z"`},
	}
	for _, c := range cases {
		got, err := json.Marshal(jsTime(c.in))
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if string(got) != c.want {
			t.Fatalf("jsTime(%v) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestJSParseInt(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"1", 1, true},
		{" 42 ", 42, true},
		{"12px", 12, true},
		{"-3", -3, true},
		{"", 0, false},
		{"abc", 0, false},
	}
	for _, c := range cases {
		got, ok := jsParseInt(c.in)
		if ok != c.ok || got != c.want {
			t.Fatalf("jsParseInt(%q) = %d,%v want %d,%v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestPRISMAConnectionError(t *testing.T) {
	// A transport failure gets the Prisma wording captured from the baseline app.
	got := prismaError("posts.findMany", errors.New("conn closed")).Error()
	want := "\nInvalid `prisma.posts.findMany()` invocation:\n\n\nServer has closed the connection."
	if got != want {
		t.Fatalf("prismaError = %q, want %q", got, want)
	}
}
