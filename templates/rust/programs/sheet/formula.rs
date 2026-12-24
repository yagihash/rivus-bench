// formula: the tree of a formula.
use crate::cell::{Range, Ref};
use crate::value::Value;

/// Node is a part of a formula.
pub enum Node {
    Lit(Value),
    Cell(Ref),
    Span(Range),
    Binary(char, Box<Node>, Box<Node>),
    Call(String, Vec<Node>),
}

impl Node {
    /// refs lists the cells that the node reads.
    pub fn refs(&self) -> Vec<Ref> {
        {{probe}}
        match self {
            Node::Lit(_) => Vec::new(),
            Node::Cell(r) => vec![*r],
            Node::Span(range) => range.refs(),
            Node::Binary(_, left, right) => {
                let mut refs = left.refs();
                refs.extend(right.refs());
                refs
            }
            Node::Call(_, args) => {
                let mut refs = Vec::new();
                for a in args {
                    refs.extend(a.refs());
                }
                refs
            }
        }
    }
}
