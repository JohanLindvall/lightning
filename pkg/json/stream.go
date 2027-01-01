package json

import (
	"errors"
	"fmt"
	"io"
	"iter"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

// Reader walks one JSON document at a time as it arrives from an io.Reader, through a
// bounded buffer.
//
// It follows the contract of the in-memory walkers, with the same path descent, sentinels
// and handling of [ErrStop] and null, except for lifetime: what a callback receives is
// valid only until the callback returns, because it points into a buffer the next refill
// may overwrite. Copy anything that is kept, with [UnescapeStringCopy], strings.Clone or
// append([]byte(nil), v...).
//
// Several calls may read one document, forward only. Each resolves its path from where
// the previous call stopped, staying inside the open objects the two paths share. A key
// already passed, or inside a value already read whole, is ErrKeyNotFound. Looking for a
// missing key passes over the rest of its object, and a call with no keys consumes the
// root value.
//
// The buffer starts at 64 KiB ([WithBufferSize]) and grows only to fit one value, up to
// [WithMaxElement], past which the walk fails with [ErrElementTooLarge]. Values the walk
// does not want are streamed past without being buffered whole.
//
// A failure of the underlying reader is returned wrapped. A Reader is not safe for
// concurrent use.
type Reader struct {
	r   io.Reader
	buf []byte
	// hold is the first byte still needed: the value being assembled, or the key of the
	// member it belongs to. pos is the scan cursor. fill moves both when it compacts, so
	// no index may be kept across a call that can refill.
	hold, pos, end int
	maxBuf         int
	consumed       int64
	rerr           error // the reader's error, once it has given one
	sc             unstable.ValueScanner

	// Where the last call left the walk. open holds the keys of the nested objects
	// entered and not yet closed, excluding the root, for which entered is set. after
	// means the cursor is just past a member's value. pending is the closer of a
	// container a callback stopped inside, whose remainder is still to be skipped. done
	// means the root value has been consumed.
	open    []string
	entered bool
	after   bool
	pending byte
	done    bool
}

// ErrElementTooLarge reports a value larger than the limit set by [WithMaxElement].
var ErrElementTooLarge = errors.New("json: element exceeds the buffer limit")

// ReaderOption configures a [Reader].
type ReaderOption func(*readerConfig)

type readerConfig struct{ bufSize, maxElem int }

const (
	defaultReaderBuffer = 64 << 10
	defaultMaxElement   = 64 << 20
	// skipProbe bounds the bytes skip offers SkipValue before using the resumable
	// scanner, so that a failed probe does not cost a scan of the whole buffer.
	skipProbe = 4 << 10
)

// errMoreInput never reaches a caller. It marks a value the buffered bytes do not settle,
// which valueMore then resolves as it does any scan error.
var errMoreInput = errors.New("json: value continues past the buffered bytes")

// The fast paths of space, colon and afterElement are written out at their hot call
// sites. They are past the inline budget, and even an inlined (byte, bool) helper is
// measurably slower.

// WithBufferSize sets the initial buffer size, 64 KiB by default. The buffer grows to fit
// one value, up to [WithMaxElement], so this does not limit what the reader accepts.
func WithBufferSize(n int) ReaderOption {
	return func(c *readerConfig) {
		if n > 0 {
			c.bufSize = n
		}
	}
}

// WithMaxElement sets the largest buffer the reader may allocate to hold one value, 64
// MiB by default. A value that does not fit fails the walk with [ErrElementTooLarge].
func WithMaxElement(n int) ReaderOption {
	return func(c *readerConfig) {
		if n > 0 {
			c.maxElem = n
		}
	}
}

// NewReader returns a Reader for the document on r.
func NewReader(r io.Reader, opts ...ReaderOption) *Reader {
	c := readerConfig{bufSize: defaultReaderBuffer, maxElem: defaultMaxElement}
	for _, o := range opts {
		o(&c)
	}
	return &Reader{r: r, buf: make([]byte, min(c.bufSize, c.maxElem)), maxBuf: c.maxElem}
}

// Reset starts a new document on rd, keeping the options and the buffer already grown.
func (r *Reader) Reset(rd io.Reader) {
	r.r = rd
	r.hold, r.pos, r.end = 0, 0, 0
	r.consumed, r.rerr = 0, nil
	r.open, r.entered, r.after, r.pending, r.done = r.open[:0], false, false, 0, false
}

// Consumed reports how many bytes have been read from the underlying reader. That is
// ahead of the walk by the bytes [Reader.Buffered] returns.
func (r *Reader) Consumed() int64 { return r.consumed }

// Buffered returns the bytes read but not yet walked, valid until the next call on r.
// Followed by the underlying reader they are the remainder of the stream.
func (r *Reader) Buffered() []byte { return r.buf[r.pos:r.end] }

// ArrayEach calls fn for every element of the array at the path keys, or of the root
// array with no keys. It is [ArrayEach] over a stream, except that the value is valid
// only until fn returns; see [Reader].
func (r *Reader) ArrayEach(fn func(value []byte) error, keys ...string) error {
	if err := r.enter(keys); err != nil {
		return err
	}
	stopped, err := r.arrayEach(fn)
	return r.leave(stopped, err, ']')
}

// leave records where a walk ended: past its container, or, when the callback
// stopped it, inside one whose closer is still to come.
func (r *Reader) leave(stopped bool, err error, closer byte) error {
	if err != nil {
		return err
	}
	if stopped {
		r.pending = closer
	}
	r.after = true
	return nil
}

// arrayEach walks the array at the cursor. stopped reports a callback's ErrStop, which
// leaves the cursor just past that element.
func (r *Reader) arrayEach(fn func(value []byte) error) (stopped bool, _ error) {
	c, err := r.space()
	if err != nil {
		return false, err
	}
	if c != '[' {
		return false, r.emptyOrExpect(unstable.ErrExpectArray)
	}
	r.pos++
	if c, err = r.space(); err != nil {
		return false, err
	}
	if c == ']' {
		r.pos++
		return false, nil
	}
	for {
		r.hold = r.pos
		// SkipValue's arms, written out; see arrayEach in get.go. Only a number ending
		// exactly at the end of the buffered bytes may continue in the next chunk. Every
		// other kind is settled by a byte already read.
		buf := r.buf[:r.end]
		var end int
		var err error
		switch c := buf[r.pos]; {
		case uint(c)-'-' <= 12:
			if end, err = unstable.SkipNumber(buf, r.pos); err == nil && end == r.end && r.rerr == nil {
				err = errMoreInput
			}
		case c == '"':
			end, err = unstable.SkipString(buf, r.pos)
		case c == '{':
			end, err = unstable.SkipObject(buf, r.pos)
		default:
			end, err = unstable.SkipValue(buf, r.pos)
		}
		if err != nil {
			if end, err = r.valueMore(); err != nil {
				return false, err
			}
		}
		if err := fn(r.buf[r.pos:end]); err != nil {
			if err == ErrStop || errors.Is(err, ErrStop) {
				r.hold, r.pos = end, end
				return true, nil
			}
			return false, err
		}
		r.hold, r.pos = end, end
		// afterElement's fast path. Nothing is consumed before falling back to it.
		if uint(r.pos) < uint(r.end) {
			if c := r.buf[r.pos]; c > ' ' {
				if c == ']' {
					r.pos++
					return false, nil
				}
				if c == ',' && uint(r.pos+1) < uint(r.end) && r.buf[r.pos+1] > ' ' {
					r.pos++
					continue
				}
			}
		}
		done, err2 := r.afterElement(']')
		if done || err2 != nil {
			return false, err2
		}
	}
}

// ObjectEach calls fn for every member of the object at the path keys, or of the root
// object with no keys. It is [ObjectEach] over a stream, except that both the key and the
// value are valid only until fn returns; see [Reader].
func (r *Reader) ObjectEach(fn func(key string, value []byte) error, keys ...string) error {
	if err := r.enter(keys); err != nil {
		return err
	}
	stopped, err := r.objectEach(fn)
	return r.leave(stopped, err, '}')
}

// objectEach walks the object at the cursor; stopped is as in arrayEach.
func (r *Reader) objectEach(fn func(key string, value []byte) error) (stopped bool, _ error) {
	c, err := r.space()
	if err != nil {
		return false, err
	}
	if c != '{' {
		return false, r.emptyOrExpect(unstable.ErrExpectObject)
	}
	r.pos++
	for {
		// space's fast path.
		c := byte(0)
		if uint(r.pos) < uint(r.end) {
			c = r.buf[r.pos]
		}
		if c <= ' ' {
			var err error
			if c, err = r.space(); err != nil {
				return false, err
			}
		}
		if c == '}' {
			r.pos++
			return false, nil
		}
		// The hold stays at the key while the value is scanned, because fn gets both. The
		// key string is made only afterwards: a refill may move its bytes.
		if c != '"' {
			return false, unstable.ErrInvalidJSON
		}
		r.hold = r.pos
		// One scan finds the key's end and whether it holds an escape; see getMany.
		kbuf := r.buf[:r.end]
		clean := false
		var kend int
		var err error
		if k := unstable.IndexCloseOrEscapeAt(kbuf, r.pos+1); uint(k) < uint(r.end) && kbuf[k] == '"' {
			kend, clean = k+1, true
		} else if kend, err = unstable.SkipString(kbuf, r.pos); err != nil {
			if kend, err = r.valueMore(); err != nil {
				return false, err
			}
		}
		klen := kend - r.pos
		r.pos = kend
		// colon's fast path.
		if uint(r.pos+1) < uint(r.end) && r.buf[r.pos] == ':' && r.buf[r.pos+1] > ' ' {
			r.pos++
		} else if err := r.colon(); err != nil {
			return false, err
		}
		// SkipValue's arms, written out; see arrayEach. The buffer is taken again because
		// the key's scan may have refilled it.
		buf := r.buf[:r.end]
		var end int
		switch c := buf[r.pos]; {
		case uint(c)-'-' <= 12:
			if end, err = unstable.SkipNumber(buf, r.pos); err == nil && end == r.end && r.rerr == nil {
				err = errMoreInput
			}
		case c == '"':
			end, err = unstable.SkipString(buf, r.pos)
		case c == '{':
			end, err = unstable.SkipObject(buf, r.pos)
		default:
			end, err = unstable.SkipValue(buf, r.pos)
		}
		if err != nil {
			if end, err = r.valueMore(); err != nil {
				return false, err
			}
		}
		// Compaction shifts every index equally, so the key is still klen bytes from
		// hold.
		var key string
		if clean {
			key = unstable.UnsafeStr(r.buf[r.hold+1 : r.hold+klen-1])
		} else if key, err = String(r.buf[r.hold : r.hold+klen]); err != nil {
			return false, err
		}
		if err := fn(key, r.buf[r.pos:end]); err != nil {
			if err == ErrStop || errors.Is(err, ErrStop) {
				r.hold, r.pos = end, end
				return true, nil
			}
			return false, err
		}
		r.hold, r.pos = end, end
		// See arrayEach.
		if uint(r.pos) < uint(r.end) {
			if c := r.buf[r.pos]; c > ' ' {
				if c == '}' {
					r.pos++
					return false, nil
				}
				if c == ',' && uint(r.pos+1) < uint(r.end) && r.buf[r.pos+1] > ' ' {
					r.pos++
					continue
				}
			}
		}
		done, err := r.afterElement('}')
		if done || err != nil {
			return false, err
		}
	}
}

// Get returns the raw value at the path keys once it is complete, following [Get]'s
// conventions. It is valid until the next call on r. What precedes it is streamed past,
// not buffered whole. A missing key is ErrKeyNotFound.
func (r *Reader) Get(keys ...string) ([]byte, error) {
	if err := r.enter(keys); err != nil {
		return nil, err
	}
	if _, err := r.space(); err != nil {
		return nil, err
	}
	r.hold = r.pos
	end, err := r.value()
	if err != nil {
		return nil, err
	}
	v := r.buf[r.pos:end]
	r.hold, r.pos = end, end
	r.after = true
	return v, nil
}

// Elements is [Reader.ArrayEach] as an iterator: it yields each element, then at most one
// (nil, err) if the walk fails. An element is valid only for its iteration of the loop.
// Breaking out of the loop ends the walk cleanly.
func (r *Reader) Elements(keys ...string) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		err := r.ArrayEach(func(v []byte) error {
			if !yield(v, nil) {
				return ErrStop
			}
			return nil
		}, keys...)
		if err != nil {
			yield(nil, err)
		}
	}
}

// enter descends the path, leaving pos at the value the last key names, or unmoved with
// no keys. It resolves the path from where the last call left the walk: objects the path
// does not share are closed by skipping what remains of them.
func (r *Reader) enter(keys []string) error {
	if closer := r.pending; closer != 0 {
		r.pending = 0
		if err := r.skipRest(closer); err != nil {
			return err
		}
	}
	if r.done {
		return unstable.ErrKeyNotFound
	}
	if len(keys) == 0 {
		if r.entered {
			return unstable.ErrKeyNotFound
		}
		r.done = true
		return nil
	}
	// n is how many open objects the path shares.
	n := 0
	for n < len(r.open) && n < len(keys)-1 && r.open[n] == keys[n] {
		n++
	}
	for len(r.open) > n {
		if err := r.skipRest('}'); err != nil {
			return err
		}
		r.open = r.open[:len(r.open)-1]
	}
	// If continuing, the first remaining key is looked for after the cursor in the
	// innermost open object. Every later key opens a new object.
	continuing := r.entered && r.after
	for i, key := range keys[n:] {
		c := byte(0)
		var err error
		if !continuing || i > 0 {
			if c, err = r.space(); err != nil {
				return err
			}
			if c != '{' {
				return unstable.ErrExpectObject
			}
			r.pos++
			r.entered = true
		} else {
			done, err := r.afterElement('}')
			if err != nil {
				return err
			}
			if done {
				r.after = true
				return r.closed(n)
			}
		}
		for {
			// The fast paths of space, colon and afterElement, as in objectEach.
			c = 0
			if uint(r.pos) < uint(r.end) {
				c = r.buf[r.pos]
			}
			if c <= ' ' {
				if c, err = r.space(); err != nil {
					return err
				}
			}
			if c == '}' {
				r.pos++
				return r.closed(n + i)
			}
			if c != '"' {
				return unstable.ErrInvalidJSON
			}
			r.hold = r.pos
			// See objectEach.
			var k string
			kbuf := r.buf[:r.end]
			if e := unstable.IndexCloseOrEscapeAt(kbuf, r.pos+1); uint(e) < uint(r.end) && kbuf[e] == '"' {
				k, r.pos = unstable.UnsafeStr(kbuf[r.pos+1:e]), e+1
			} else if k, err = r.key(); err != nil {
				return err
			}
			// The key has been compared, so it need not outlive the value.
			match := k == key
			r.hold = r.pos
			if uint(r.pos+1) < uint(r.end) && r.buf[r.pos] == ':' && r.buf[r.pos+1] > ' ' {
				r.pos++
			} else if err := r.colon(); err != nil {
				return err
			}
			if match {
				break
			}
			if err := r.skip(); err != nil {
				return err
			}
			r.hold = r.pos
			if uint(r.pos) < uint(r.end) {
				if c := r.buf[r.pos]; c > ' ' {
					if c == '}' {
						r.pos++
						return r.closed(n + i)
					}
					if c == ',' && uint(r.pos+1) < uint(r.end) && r.buf[r.pos+1] > ' ' {
						r.pos++
						r.hold = r.pos
						continue
					}
				}
			}
			done, err := r.afterElement('}')
			if err != nil {
				return err
			}
			if done {
				return r.closed(n + i)
			}
		}
		if i < len(keys)-n-1 {
			// The object this key names stays open while the next key is looked for in
			// it.
			r.open = append(r.open, key)
		}
	}
	r.after = false
	return nil
}

// closed records that the object a key was looked for in has been passed to its closing
// brace, and reports the miss. That object is the root if d is 0, otherwise the value of
// open[d-1].
func (r *Reader) closed(d int) error {
	r.after = true
	if d == 0 {
		r.open, r.done = r.open[:0], true
		return unstable.ErrKeyNotFound
	}
	if d-1 < len(r.open) {
		r.open = r.open[:d-1]
	}
	return unstable.ErrKeyNotFound
}

// skipRest skips what remains of the innermost open container, from just past a value to
// just past the closer.
func (r *Reader) skipRest(closer byte) error {
	for {
		done, err := r.afterElement(closer)
		if done || err != nil {
			return err
		}
		if closer == '}' {
			if _, err := r.key(); err != nil {
				return err
			}
			if err := r.colon(); err != nil {
				return err
			}
		}
		if err := r.skip(); err != nil {
			return err
		}
	}
}

// afterElement reads the separator after a member or element and reports whether it was
// the closer. After a comma it leaves pos at the next member or element.
func (r *Reader) afterElement(closer byte) (bool, error) {
	c := byte(0)
	if r.pos < r.end && r.buf[r.pos] > ' ' {
		c = r.buf[r.pos]
	} else {
		var err error
		if c, err = r.space(); err != nil {
			return false, err
		}
	}
	switch c {
	case closer:
		r.pos++
		return true, nil
	case ',':
		r.pos++
		r.hold = r.pos
		if r.pos < r.end && r.buf[r.pos] > ' ' {
			return false, nil
		}
		_, err := r.space()
		return false, err
	}
	return false, unstable.ErrInvalidJSON
}

// colon reads the separator after a key and leaves pos on the value's first byte.
func (r *Reader) colon() error {
	c, err := r.peek()
	if err != nil {
		return err
	}
	if c != ':' {
		return unstable.ErrExpectColon
	}
	r.pos++
	_, err = r.peek()
	return err
}

// key reads a member's key. The returned string aliases the buffer unless the key holds
// an escape, so it does not survive a refill.
func (r *Reader) key() (string, error) {
	if uint(r.pos) >= uint(r.end) || r.buf[r.pos] != '"' {
		return "", unstable.ErrInvalidJSON
	}
	// See objectEach.
	buf := r.buf[:r.end]
	if k := unstable.IndexCloseOrEscapeAt(buf, r.pos+1); uint(k) < uint(r.end) && buf[k] == '"' {
		s := unstable.UnsafeStr(buf[r.pos+1 : k])
		r.pos = k + 1
		return s, nil
	}
	end, err := unstable.SkipString(buf, r.pos)
	if err != nil {
		if end, err = r.valueMore(); err != nil {
			return "", err
		}
	}
	k, err := String(r.buf[r.pos:end])
	if err != nil {
		return "", err
	}
	r.pos = end
	return k, nil
}

// emptyOrExpect handles a value that is not the wanted container: null counts as an empty
// one and is consumed, anything else is want.
func (r *Reader) emptyOrExpect(want error) error {
	if r.buf[r.pos] != 'n' {
		return want
	}
	// Buffer the byte after the literal too, since null must end at a token boundary; see
	// isNullToken.
	for r.end-r.pos < 5 && r.rerr == nil {
		if err := r.fill(); err != nil && !errors.Is(err, io.EOF) {
			return r.readErr(err)
		}
	}
	if r.end-r.pos < 4 || string(r.buf[r.pos:r.pos+4]) != "null" {
		return want
	}
	if r.end-r.pos == 4 {
		r.pos += 4
		r.hold = r.pos
		return nil
	}
	switch c := r.buf[r.pos+4]; {
	case c <= ' ', c == ',', c == '}', c == ']':
		r.pos += 4
		r.hold = r.pos
		return nil
	}
	return want
}

// peek skips whitespace, refilling as needed, and returns the byte at pos. It leaves the
// hold alone, for use while a key is pinned.
func (r *Reader) peek() (byte, error) {
	for {
		r.pos = unstable.SkipWS(r.buf[:r.end], r.pos)
		if r.pos < r.end {
			return r.buf[r.pos], nil
		}
		if err := r.fill(); err != nil {
			return 0, r.readErr(err)
		}
	}
}

// space is peek for when nothing is pinned: it moves the hold along, so whitespace is
// dropped rather than buffered.
func (r *Reader) space() (byte, error) {
	for {
		r.pos = unstable.SkipWS(r.buf[:r.end], r.pos)
		r.hold = r.pos
		if r.pos < r.end {
			return r.buf[r.pos], nil
		}
		if err := r.fill(); err != nil {
			return 0, r.readErr(err)
		}
	}
}

// readErr turns a fill failure into the error a walk reports.
func (r *Reader) readErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, io.EOF):
		return unstable.ErrTruncated
	case errors.Is(err, ErrElementTooLarge):
		return err
	}
	return fmt.Errorf("json: read: %w", err)
}

// value buffers the value at pos whole and returns the index just past it. pos still
// marks its start, though fill may have moved it.
func (r *Reader) value() (int, error) {
	end, err := unstable.SkipValue(r.buf[:r.end], r.pos)
	switch {
	case err == nil && (end < r.end || r.rerr != nil || !startsNumber(r.buf[r.pos])):
		// A number ending where the buffered bytes do may continue in the next chunk.
		return end, nil
	case err != nil && r.rerr != nil:
		// Nothing more can arrive to change the verdict.
		return 0, r.wrap(err)
	}
	return r.valueMore()
}

// valueMore is value for when a scan of the buffered bytes did not settle the value. It
// refills first, since rescanning the same bytes would fail again, and then uses the
// resumable scanner, which reads each byte once however many refills the value takes.
func (r *Reader) valueMore() (int, error) {
	if r.rerr == nil {
		if err := r.fill(); err != nil && !errors.Is(err, io.EOF) {
			return 0, r.readErr(err)
		}
	}
	r.sc.ResetFast()
	scanned := r.pos
	for {
		final := r.rerr != nil
		n, done, err := r.sc.Feed(r.buf[scanned:r.end], final)
		scanned += n
		if err != nil {
			return 0, r.wrap(err)
		}
		if done {
			return scanned, nil
		}
		if final {
			return 0, r.wrap(unstable.ErrTruncated)
		}
		before := r.pos
		if err := r.fill(); err != nil && !errors.Is(err, io.EOF) {
			return 0, r.readErr(err)
		}
		scanned -= before - r.pos
	}
}

// skip steps past the value at pos without buffering it whole.
func (r *Reader) skip() error {
	// Probe the buffered bytes once. Only success is taken: a failure may be malformed
	// input or a value that continues, and the scanner below tells them apart. end < lim
	// means the scan stopped on a byte it saw, so later bytes cannot change the answer.
	// Never refill to make the value fit, or a large one would grow the buffer.
	lim := r.end
	if lim-r.pos > skipProbe {
		lim = r.pos + skipProbe
	}
	// SkipValue's arms, written out; see arrayEach.
	if buf := r.buf[:lim]; uint(r.pos) < uint(lim) {
		var end int
		var err error
		switch c := buf[r.pos]; {
		case c == '"':
			end, err = unstable.SkipString(buf, r.pos)
		case c == '{':
			end, err = unstable.SkipObject(buf, r.pos)
		case uint(c)-'-' <= 12:
			end, err = unstable.SkipNumber(buf, r.pos)
		default:
			end, err = unstable.SkipValue(buf, r.pos)
		}
		if err == nil && end < lim {
			r.pos, r.hold = end, end
			return nil
		}
	}
	r.sc.ResetFast()
	for {
		final := r.rerr != nil
		n, done, err := r.sc.Feed(r.buf[r.pos:r.end], final)
		r.pos += n
		r.hold = r.pos
		if err != nil {
			return r.wrap(err)
		}
		if done {
			return nil
		}
		if final {
			return r.wrap(unstable.ErrTruncated)
		}
		if err := r.fill(); err != nil && !errors.Is(err, io.EOF) {
			return r.readErr(err)
		}
	}
}

// fill reads more of the document. A full buffer is first compacted down to hold, or
// grown if hold is already at the front. It returns io.EOF when the source is exhausted,
// and the caller decides whether that is an error.
func (r *Reader) fill() error {
	if r.rerr != nil {
		return r.rerr
	}
	if r.end == len(r.buf) {
		if r.hold > 0 {
			copy(r.buf, r.buf[r.hold:r.end])
			shift := r.hold
			r.end -= shift
			r.pos -= shift
			r.hold = 0
		} else {
			if len(r.buf) >= r.maxBuf {
				return ErrElementTooLarge
			}
			n := len(r.buf) * 2
			if n > r.maxBuf {
				n = r.maxBuf
			}
			grown := make([]byte, n)
			copy(grown, r.buf[:r.end])
			r.buf = grown
		}
	}
	// Like bufio, give up after 100 reads that return (0, nil).
	for i := 0; i < 100; i++ {
		n, err := r.r.Read(r.buf[r.end:])
		r.end += n
		r.consumed += int64(n)
		if err != nil {
			r.rerr = err
			if n > 0 {
				return nil
			}
			return err
		}
		if n > 0 {
			return nil
		}
	}
	r.rerr = io.ErrNoProgress
	return r.rerr
}

// wrap returns err, except that truncation caused by a failure of the underlying reader
// is reported as that failure.
func (r *Reader) wrap(err error) error {
	if errors.Is(err, unstable.ErrTruncated) && r.rerr != nil && !errors.Is(r.rerr, io.EOF) {
		return fmt.Errorf("json: read: %w", r.rerr)
	}
	return err
}

// startsNumber reports whether SkipValue would scan a value starting with c as a number.
func startsNumber(c byte) bool {
	return c != '"' && c != '{' && c != '[' && c != 't' && c != 'f' && c != 'n'
}
