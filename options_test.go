package lenex

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

// zipFiles packs the files into an archive, in order.
func zipFiles(t *testing.T, files ...string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create("meet.lef")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// paddedXML is a valid document of exactly size bytes.
func paddedXML(size int) string {
	return testXML + strings.Repeat(" ", size-len(testXML))
}

func TestParseMaxBytes(t *testing.T) {
	const limit = 4096
	over := zipFiles(t, paddedXML(limit+1))

	// The central directory claims that the file unpacks to 10 bytes.
	forged := []byte(over)
	dir := bytes.LastIndex(forged, []byte("PK\x01\x02"))
	binary.LittleEndian.PutUint32(forged[dir+24:], 10)

	const ok, tooLarge, otherErr = "ok", "too large", "other error"
	tests := []struct {
		name  string
		input string
		opts  []Option
		want  string
	}{
		{"plain at the limit", paddedXML(limit), []Option{WithMaxBytes(limit)}, ok},
		{"plain over the limit", paddedXML(limit + 1), []Option{WithMaxBytes(limit)}, tooLarge},
		{"zip at the limit", zipFiles(t, paddedXML(limit)), []Option{WithMaxBytes(limit)}, ok},
		{"zip over the limit", over, []Option{WithMaxBytes(limit)}, tooLarge},
		{"archive itself over the limit", zipFiles(t, testXML), []Option{WithMaxBytes(60)}, tooLarge},
		{"forged size", string(forged), []Option{WithMaxBytes(limit)}, otherErr},
		{"other files are not unpacked", zipFiles(t, testXML, paddedXML(limit+1)), []Option{WithMaxBytes(limit)}, ok},
		{"nested archive", zipFiles(t, over), []Option{WithMaxBytes(limit)}, otherErr},
		{"zero", testXML, []Option{WithMaxBytes(0)}, tooLarge},
		{"negative", testXML, []Option{WithMaxBytes(-1)}, tooLarge},
		{"no limit", testXML, []Option{WithMaxBytes(math.MaxInt64)}, ok},
		{"zip, no limit", over, []Option{WithMaxBytes(math.MaxInt64)}, ok},
		{"default at the limit", zipFiles(t, paddedXML(DefaultMaxBytes)), nil, ok},
		{"default over the limit", zipFiles(t, paddedXML(DefaultMaxBytes+1)), nil, tooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Parse(strings.NewReader(tt.input), tt.opts...)
			got := ok
			if errors.Is(err, ErrTooLarge) {
				got = tooLarge
			} else if err != nil {
				got = otherErr
			}
			if got != tt.want {
				t.Errorf("got %s (%v), want %s", got, err, tt.want)
			}
		})
	}
}

type endlessReader struct{ read int64 }

func (r *endlessReader) Read(p []byte) (int, error) {
	r.read += int64(len(p))
	return len(p), nil
}

func TestParseStopsReadingAtLimit(t *testing.T) {
	r := &endlessReader{}
	if _, _, err := Parse(r, WithMaxBytes(1000)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v, want ErrTooLarge", err)
	}
	if r.read != 1001 {
		t.Errorf("read %d bytes, want 1001", r.read)
	}
}
