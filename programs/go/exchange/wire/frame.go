// Package wire is the binary protocol of the gateway. A frame is a length of two bytes, a type byte and a body of
// fixed-width fields: a text is padded with zero bytes, and a number is four bytes, big-endian.
package wire

import (
	"bytes"
	"encoding/binary"
)

// Frame is one whole frame taken from the stream.
type Frame struct {
	Type byte
	Body []byte
}

// Reframer puts frames together from chunks that may cut them anywhere.
type Reframer struct {
	buf []byte
}

// Feed takes the next chunk and returns the frames that are whole now.
func (r *Reframer) Feed(chunk []byte) []Frame {
	r.buf = append(r.buf, chunk...)
	var frames []Frame
	for len(r.buf) >= 3 {
		size := int(binary.BigEndian.Uint16(r.buf))
		if size < 1 || len(r.buf) < 2+size {
			break
		}
		body := append([]byte(nil), r.buf[3:2+size]...)
		frames = append(frames, Frame{Type: r.buf[2], Body: body})
		r.buf = r.buf[2+size:]
	}
	return frames
}

// encoder builds one frame.
type encoder struct {
	body []byte
}

func (e *encoder) text(s string, width int) {
	field := make([]byte, width)
	copy(field, s)
	e.body = append(e.body, field...)
}

func (e *encoder) num(v int) {
	e.body = binary.BigEndian.AppendUint32(e.body, uint32(int32(v)))
}

func (e *encoder) char(c byte) {
	e.body = append(e.body, c)
}

func (e *encoder) frame(kind byte) []byte {
	head := binary.BigEndian.AppendUint16(nil, uint16(len(e.body)+1))
	head = append(head, kind)
	return append(head, e.body...)
}

// decoder reads the fields of a body in their order.
type decoder struct {
	body []byte
	off  int
	bad  bool
}

func (d *decoder) take(width int) []byte {
	if d.off+width > len(d.body) {
		d.bad = true
		return make([]byte, width)
	}
	field := d.body[d.off : d.off+width]
	d.off += width
	return field
}

func (d *decoder) text(width int) string {
	return string(bytes.TrimRight(d.take(width), "\x00"))
}

func (d *decoder) num() int {
	return int(int32(binary.BigEndian.Uint32(d.take(4))))
}

func (d *decoder) char() byte {
	return d.take(1)[0]
}
