use crate::bench::{source, source_string};
use crate::tree::{Node, NodeS};

pub fn d0(root: &mut Node) {
    let mut n: &mut Node = &mut *root;
    n.put(source(0), source(2), 3);
    n = &mut n.kids[0];
    n.put(1, 1, 3);
    n = &mut *root;
    n.put(source(1), 1, 3);
}

pub fn s_d0(root: &mut NodeS) {
    let mut n: &mut NodeS = &mut *root;
    n.put(source_string(0), source_string(2), 3);
    n = &mut n.kids[0];
    n.put("a".to_string(), "a".to_string(), 3);
    n = &mut *root;
    n.put(source_string(1), "a".to_string(), 3);
}
