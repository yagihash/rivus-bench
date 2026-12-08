// The request that the decoder makes of the frames, and its text in the audit line.
use std::fmt;

/// Item is the body of a request.
#[derive(Clone, Default)]
pub struct Item {
    pub name: String,
    pub qty: i64,
    pub note: String,
}

/// Request is what the decoder makes of the frames.
#[derive(Default)]
pub struct Request {
    pub id: i64,
    pub tag: String,
    pub item: Item,
}

/// The text of a request in the audit line: format! calls it.
impl fmt::Display for Request {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        {{probe}}
        write!(f, "req {} tag={}", self.id, self.tag)
    }
}
