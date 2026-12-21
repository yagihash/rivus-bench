use crate::bench::{sink, source, sink_string, source_string};

pub fn u0() {
    sink(0, biglib::pass0(source(0)));
}

pub fn s_u0() {
    sink_string(0, &biglib::s_pass0(source_string(0)));
}

pub fn u1() {
    sink(1, biglib::store1(source(1)));
}

pub fn s_u1() {
    sink_string(1, &biglib::s_store1(source_string(1)));
}

pub fn u2() {
    let f = |v: i64| { sink(2, v); };
    biglib::cb2(source(2), &f);
}

pub fn s_u2() {
    let f = |v: String| { sink_string(2, &v); };
    biglib::s_cb2(source_string(2), &f);
}

pub fn u3() {
    sink(3, biglib::drop3(source(3)));
}

pub fn s_u3() {
    sink_string(3, &biglib::s_drop3(source_string(3)));
}

pub fn u4() {
    sink(4, biglib::store_other4(source(4)));
}

pub fn s_u4() {
    sink_string(4, &biglib::s_store_other4(source_string(4)));
}
