// Boxed is a one-slot store: a value goes in by put and comes out by fetch.
pub struct Boxed {
    v: i64,
}

impl Boxed {
    pub fn new() -> Boxed {
        {{probe}}
        Boxed { v: 0 }
    }

    pub fn put(&mut self, x: i64) {
        {{probe}}
        self.v = x;
    }

    pub fn fetch(&self) -> i64 {
        {{probe}}
        self.v
    }
}
