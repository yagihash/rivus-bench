// The fake network (docs/G15-PLAN.md §2): an ordered inbox of frames that the scenario was given, and an outbox. No thread, no clock, no I/O, and no call of a source or a sink.

/// Frame is one unit of the wire: a kind, a number and a text.
#[derive(Clone)]
pub struct Frame {
    pub kind: i64,
    pub n: i64,
    pub text: String,
}

/// Conn is a fake connection.
pub struct Conn {
    inbox: Vec<Frame>,
    outbox: Vec<Frame>,
    pos: usize,
}

impl Conn {
    pub fn new() -> Conn {
        {{probe}}
        Conn { inbox: Vec::new(), outbox: Vec::new(), pos: 0 }
    }

    /// push puts a frame at the end of the inbox.
    pub fn push(&mut self, f: Frame) {
        {{probe}}
        self.inbox.push(f);
    }

    /// read returns the next frame of the inbox, and None when there is none.
    pub fn read(&mut self) -> Option<Frame> {
        {{probe}}
        let f = self.inbox.get(self.pos)?.clone();
        self.pos += 1;
        Some(f)
    }

    /// write appends a frame to the outbox.
    pub fn write(&mut self, f: Frame) {
        {{probe}}
        self.outbox.push(f);
    }

    /// sent returns the outbox in the order of the writes.
    pub fn sent(&self) -> &[Frame] {
        {{probe}}
        &self.outbox
    }
}
