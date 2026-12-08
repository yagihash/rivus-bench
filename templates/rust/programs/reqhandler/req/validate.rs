// validate: the branches on the values of a request.
use crate::req_types::Request;
use std::fmt;

/// Refusal is the reason a request is refused.
pub enum Refusal {
    ZeroQty,
    LongTag,
}

impl Refusal {
    /// status is the response status of a refusal.
    pub fn status(&self) -> i64 {
        {{probe}}
        match self {
            Refusal::ZeroQty => 422,
            Refusal::LongTag => 431,
        }
    }
}

impl fmt::Display for Refusal {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        {{probe}}
        match self {
            Refusal::ZeroQty => write!(f, "zero quantity"),
            Refusal::LongTag => write!(f, "tag too long"),
        }
    }
}

/// validate checks a request: a zero quantity and a tag of more than six bytes are refused.
pub fn validate(r: &Request) -> Option<Refusal> {
    {{probe}}
    if r.item.qty == 0 {
        return Some(Refusal::ZeroQty);
    }
    if r.tag.len() > 6 { Some(Refusal::LongTag) } else { None }
}
