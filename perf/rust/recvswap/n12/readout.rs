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
    n = &n.kids[0];
    readout1(n);
}

pub fn readout1(mut n: &Node) {
    sink(15, n.s);
    sink(16, n.l.iter().sum());
    sink(17, n.kids[1].s);
    n = &n.kids[0];
    sink(18, n.s);
    sink(19, n.l.iter().sum());
    sink(20, n.kids[1].s);
    n = &n.kids[0];
    sink(21, n.s);
    sink(22, n.l.iter().sum());
    sink(23, n.kids[1].s);
    n = &n.kids[0];
    sink(24, n.s);
    sink(25, n.l.iter().sum());
    sink(26, n.kids[1].s);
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
    n = &n.kids[0];
    s_readout1(n);
}

pub fn s_readout1(mut n: &NodeS) {
    sink_string(15, &n.s);
    sink_string(16, &n.l.concat());
    sink_string(17, &n.kids[1].s);
    n = &n.kids[0];
    sink_string(18, &n.s);
    sink_string(19, &n.l.concat());
    sink_string(20, &n.kids[1].s);
    n = &n.kids[0];
    sink_string(21, &n.s);
    sink_string(22, &n.l.concat());
    sink_string(23, &n.kids[1].s);
    n = &n.kids[0];
    sink_string(24, &n.s);
    sink_string(25, &n.l.concat());
    sink_string(26, &n.kids[1].s);
}
