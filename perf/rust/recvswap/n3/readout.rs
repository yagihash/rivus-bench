use crate::bench::{sink, sink_string};
use crate::tree::{Node, NodeS};

pub fn readout(mut n: &Node) {
    sink(0, n.s);
    sink(1, n.l.iter().sum());
    sink(2, n.kids[1].s);
    n = &n.kids[0];
    sink(3, n.s);
    sink(4, n.l.iter().sum());
    sink(5, n.kids[1].s);
    n = &n.kids[0];
    sink(6, n.s);
    sink(7, n.l.iter().sum());
    sink(8, n.kids[1].s);
    n = &n.kids[0];
    sink(9, n.s);
    sink(10, n.l.iter().sum());
    sink(11, n.kids[1].s);
    n = &n.kids[0];
    sink(12, n.s);
    sink(13, n.l.iter().sum());
    sink(14, n.kids[1].s);
}

pub fn s_readout(mut n: &NodeS) {
    sink_string(0, &n.s);
    sink_string(1, &n.l.concat());
    sink_string(2, &n.kids[1].s);
    n = &n.kids[0];
    sink_string(3, &n.s);
    sink_string(4, &n.l.concat());
    sink_string(5, &n.kids[1].s);
    n = &n.kids[0];
    sink_string(6, &n.s);
    sink_string(7, &n.l.concat());
    sink_string(8, &n.kids[1].s);
    n = &n.kids[0];
    sink_string(9, &n.s);
    sink_string(10, &n.l.concat());
    sink_string(11, &n.kids[1].s);
    n = &n.kids[0];
    sink_string(12, &n.s);
    sink_string(13, &n.l.concat());
    sink_string(14, &n.kids[1].s);
}
