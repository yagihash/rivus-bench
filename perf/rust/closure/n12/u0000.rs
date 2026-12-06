use crate::bench::{sink, source, sink_string, source_string};

pub fn apply(f: &dyn Fn(i64) -> i64, x: i64) -> i64 { f(x) }

pub fn s_apply(f: &dyn Fn(String) -> String, x: String) -> String { f(x) }

pub fn u0() {
    let k = source(0);
    sink(0, crate::u0000::apply(&move |x| x + k, 0));
}

pub fn s_u0() {
    let k = source_string(0);
    sink_string(0, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u1() {
    let k = source(1);
    sink(1, crate::u0000::apply(&move |x| x + k, 0));
}

pub fn s_u1() {
    let k = source_string(1);
    sink_string(1, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u2() {
    let k = source(2);
    sink(2, crate::u0000::apply(&move |x| x + k, 0));
}

pub fn s_u2() {
    let k = source_string(2);
    sink_string(2, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u3() {
    let k = source(3);
    sink(3, crate::u0000::apply(&move |x| x + k, 0));
}

pub fn s_u3() {
    let k = source_string(3);
    sink_string(3, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u4() {
    let k = source(4);
    sink(4, crate::u0000::apply(&move |x| x + k, 0));
}

pub fn s_u4() {
    let k = source_string(4);
    sink_string(4, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}
