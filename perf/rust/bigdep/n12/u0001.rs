use crate::bench::{sink, source, sink_string, source_string};

pub fn u5() {
    let f = |v: i64| { sink(5, v); };
    biglib::cb_const5(source(5), &f);
}

pub fn s_u5() {
    let f = |v: String| { sink_string(5, &v); };
    biglib::s_cb_const5(source_string(5), &f);
}
