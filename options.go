package lenex

import "errors"

// DefaultMaxBytes is the size limit Parse applies without WithMaxBytes: 64 MiB.
const DefaultMaxBytes = 64 << 20

// ErrTooLarge is returned (wrapped) by Parse when the input, or the XML
// unpacked from it, exceeds the size limit. Check for it with errors.Is.
var ErrTooLarge = errors.New("lenex file too large")

// Option configures Parse.
type Option func(*options)

type options struct {
	maxBytes int64
}

// WithMaxBytes sets the size limit. It applies separately to the input as read
// and, for a zipped file, to the unpacked XML. A file of exactly n bytes is
// accepted. To effectively remove the limit, pass math.MaxInt64; zero is not
// "no limit" and rejects every non-empty file.
func WithMaxBytes(n int64) Option {
	return func(o *options) { o.maxBytes = n }
}
