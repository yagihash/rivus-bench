use crate::bench::{sink, source, sink_string, source_string};

pub fn u5() {
    sink(5, crate::u0000::id(source(5)));
}

pub fn s_u5() {
    sink_string(5, &crate::u0000::s_id(source_string(5)));
}

pub fn u6() {
    sink(6, crate::u0000::id(source(6)));
}

pub fn s_u6() {
    sink_string(6, &crate::u0000::s_id(source_string(6)));
}

pub fn u7() {
    sink(7, crate::u0000::id(source(7)));
}

pub fn s_u7() {
    sink_string(7, &crate::u0000::s_id(source_string(7)));
}

pub fn u8() {
    sink(8, crate::u0000::id(source(8)));
}

pub fn s_u8() {
    sink_string(8, &crate::u0000::s_id(source_string(8)));
}

pub fn u9() {
    sink(9, crate::u0000::id(source(9)));
}

pub fn s_u9() {
    sink_string(9, &crate::u0000::s_id(source_string(9)));
}
