package lenex

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math"
)

var zipMagic = []byte{'P', 'K', 0x03, 0x04}

// readXML returns the raw XML bytes from r, transparently handling both
// plain .lef (XML) and .lxf (zip-wrapped XML) inputs. Both the input and the
// unpacked XML may be at most maxBytes long.
func readXML(r io.Reader, maxBytes int64) ([]byte, error) {
	buf, err := readLimited(r, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("reading input: %w", err)
	}
	if len(buf) >= 4 && bytes.Equal(buf[:4], zipMagic) {
		return extractZipXML(buf, maxBytes)
	}
	return buf, nil
}

// readLimited reads r to the end, or fails with ErrTooLarge once it has read
// more than maxBytes. It counts the bytes read and never trusts a declared
// size, because the sizes in a zip header can be forged.
func readLimited(r io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes < math.MaxInt64 { // maxBytes+1 would overflow
		r = io.LimitReader(r, maxBytes+1)
	}
	buf, err := io.ReadAll(r)
	if int64(len(buf)) > maxBytes {
		return nil, fmt.Errorf("%w: limit is %d bytes", ErrTooLarge, maxBytes)
	}
	return buf, err
}

// extractZipXML unpacks the first file of the archive, the only one LENEX
// uses. Other files are never unpacked.
func extractZipXML(buf []byte, maxBytes int64) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if err != nil {
		return nil, fmt.Errorf("opening zip: %w", err)
	}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("opening zip entry %q: %w", f.Name, err)
		}
		data, err := readLimited(rc, maxBytes)
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("reading zip entry %q: %w", f.Name, err)
		}
		return data, nil
	}
	return nil, fmt.Errorf("zip archive contains no entries")
}
