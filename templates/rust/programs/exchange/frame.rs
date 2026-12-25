// frame: the binary protocol of the gateway. A frame is a length of two bytes, a type byte and a body of fixed-width fields: a text is
// padded with zero bytes, and a number is four bytes, big-endian.

/// Frame is one whole frame taken from the stream.
pub struct Frame {
    pub kind: u8,
    pub body: Vec<u8>,
}

/// Reframer puts frames together from chunks that may cut them anywhere.
pub struct Reframer {
    buf: Vec<u8>,
}

impl Reframer {
    pub fn new() -> Reframer {
        {{probe}}
        Reframer { buf: Vec::new() }
    }

    /// feed takes the next chunk and returns the frames that are whole now.
    pub fn feed(&mut self, chunk: &[u8]) -> Vec<Frame> {
        {{probe}}
        {{layer "buf"}}self.buf.extend_from_slice(chunk);
        let mut frames = Vec::new();
        while self.buf.len() >= 3 {
            let size = usize::from(u16::from_be_bytes([self.buf[0], self.buf[1]]));
            if size < 1 || self.buf.len() < 2 + size {
                break;
            }
            {{layer "cut"}}let body = self.buf[3..2 + size].to_vec();
            {{layer "frm"}}frames.push(Frame { kind: self.buf[2], body });
            self.buf.drain(..2 + size);
        }
        frames
    }
}

/// to_text carries the bytes of the stream in the text of a fake frame, one character for each byte.
pub fn to_text(bytes: &[u8]) -> String {
    {{probe}}
    let mut text = String::new();
    for &b in bytes {
        text.push(char::from(b));
    }
    text
}

/// to_bytes takes the bytes back out of the text of a fake frame.
pub fn to_bytes(text: &str) -> Vec<u8> {
    {{probe}}
    let mut bytes = Vec::new();
    for c in text.chars() {
        bytes.push(c as u8);
    }
    bytes
}

/// Encoder builds one frame.
pub struct Encoder {
    body: Vec<u8>,
}

impl Encoder {
    pub fn new() -> Encoder {
        {{probe}}
        Encoder { body: Vec::new() }
    }

    pub fn text(&mut self, s: &str, width: usize) {
        {{probe}}
        let mut field = vec![0u8; width];
        let n = s.len().min(width);
        {{layer "pad"}}field[..n].copy_from_slice(&s.as_bytes()[..n]);
        {{layer "putt"}}self.body.extend_from_slice(&field);
    }

    pub fn num(&mut self, v: i64) {
        {{probe}}
        {{layer "putn"}}self.body.extend_from_slice(&(v as i32).to_be_bytes());
    }

    pub fn byte(&mut self, c: u8) {
        {{probe}}
        self.body.push(c);
    }

    pub fn frame(&self, kind: u8) -> Vec<u8> {
        {{probe}}
        let mut out = ((self.body.len() + 1) as u16).to_be_bytes().to_vec();
        out.push(kind);
        {{layer "pack"}}out.extend_from_slice(&self.body);
        out
    }
}

/// Decoder reads the fields of a body in their order.
pub struct Decoder<'a> {
    body: &'a [u8],
    off: usize,
    pub bad: bool,
}

impl<'a> Decoder<'a> {
    pub fn new(body: &'a [u8]) -> Decoder<'a> {
        {{probe}}
        Decoder { body, off: 0, bad: false }
    }

    fn take(&mut self, width: usize) -> Vec<u8> {
        {{probe}}
        if self.off + width > self.body.len() {
            self.bad = true;
            return vec![0; width];
        }
        let field = self.body[self.off..self.off + width].to_vec();
        self.off += width;
        field
    }

    pub fn text(&mut self, width: usize) -> String {
        {{probe}}
        let field = self.{{layer "takt"}}take(width);
        let mut end = field.len();
        while end > 0 && field[end - 1] == 0 {
            end -= 1;
        }
        String::from_utf8_lossy(&field[..end]).into_owned()
    }

    pub fn num(&mut self) -> i64 {
        {{probe}}
        let f = self.{{layer "takn"}}take(4);
        i64::from(i32::from_be_bytes([f[0], f[1], f[2], f[3]]))
    }

    pub fn byte(&mut self) -> u8 {
        {{probe}}
        self.take(1)[0]
    }
}
