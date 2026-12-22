use crate::bench::{source, source_string};
use crate::tree::{Node, NodeS};

pub fn d2(root: &mut Node) {
    let mut n: &mut Node = &mut *root;
    for _ in 0..4 {
        n = &mut n.kids[0];
    }
    n.put(source(5), 1, 3);
    n = &mut n.kids[0];
    n.put(1, 1, 3);
}

pub fn s_d2(root: &mut NodeS) {
    let mut n: &mut NodeS = &mut *root;
    for _ in 0..4 {
        n = &mut n.kids[0];
    }
    n.put(source_string(5), "a".to_string(), 3);
    n = &mut n.kids[0];
    n.put("a".to_string(), "a".to_string(), 3);
}
