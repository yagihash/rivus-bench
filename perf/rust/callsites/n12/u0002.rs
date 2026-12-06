use crate::bench::{sink, source, sink_string, source_string};

pub fn u10() {
    sink(10, crate::u0000::id(source(10)));
}

pub fn s_u10() {
    sink_string(10, &crate::u0000::s_id(source_string(10)));
}

pub fn u11() {
    sink(11, crate::u0000::id(source(11)));
}

pub fn s_u11() {
    sink_string(11, &crate::u0000::s_id(source_string(11)));
}
