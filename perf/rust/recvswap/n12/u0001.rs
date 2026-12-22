use crate::bench::{source, source_string};
use crate::tree::{Node, NodeS};

pub fn d1(root: &mut Node) {
    let mut n: &mut Node = &mut *root;
    for _ in 0..5 {
        n = &mut n.kids[0];
    }
    n.put(1, 1, 3);
    n = &mut *root;
    n.put(source(3), source(8), 3);
    n = &mut n.kids[0];
    n.put(1, 1, 3);
    n = &mut n.kids[0];
    n.put(source(4), 1, 3);
    n = &mut n.kids[0];
    n.put(1, source(9), 3);
}

pub fn s_d1(root: &mut NodeS) {
    let mut n: &mut NodeS = &mut *root;
    for _ in 0..5 {
        n = &mut n.kids[0];
    }
    n.put("a".to_string(), "a".to_string(), 3);
    n = &mut *root;
    n.put(source_string(3), source_string(8), 3);
    n = &mut n.kids[0];
    n.put("a".to_string(), "a".to_string(), 3);
    n = &mut n.kids[0];
    n.put(source_string(4), "a".to_string(), 3);
    n = &mut n.kids[0];
    n.put("a".to_string(), source_string(9), 3);
}
