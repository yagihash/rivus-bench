use crate::bench::{sink, source, sink_string, source_string};

pub fn id(x: i64) -> i64 { x }

pub fn s_id(x: String) -> String { x }

pub fn u0() {
    sink(0, crate::u0000::id(source(0)));
}

pub fn s_u0() {
    sink_string(0, &crate::u0000::s_id(source_string(0)));
}

pub fn u1() {
    sink(1, crate::u0000::id(source(1)));
}

pub fn s_u1() {
    sink_string(1, &crate::u0000::s_id(source_string(1)));
}

pub fn u2() {
    sink(2, crate::u0000::id(source(2)));
}

pub fn s_u2() {
    sink_string(2, &crate::u0000::s_id(source_string(2)));
}

pub fn u3() {
    sink(3, crate::u0000::id(source(3)));
}

pub fn s_u3() {
    sink_string(3, &crate::u0000::s_id(source_string(3)));
}

pub fn u4() {
    sink(4, crate::u0000::id(source(4)));
}

pub fn s_u4() {
    sink_string(4, &crate::u0000::s_id(source_string(4)));
}
