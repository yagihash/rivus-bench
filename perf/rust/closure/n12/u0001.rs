use crate::bench::{sink, source, sink_string, source_string};

pub fn u5() {
    let k = source(5);
    sink(5, crate::u0000::apply(&move |x| x + k, 1));
}

pub fn s_u5() {
    let k = source_string(5);
    sink_string(5, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u6() {
    let k = source(6);
    sink(6, crate::u0000::apply(&move |x| x + k, 1));
}

pub fn s_u6() {
    let k = source_string(6);
    sink_string(6, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u7() {
    let k = source(7);
    sink(7, crate::u0000::apply(&move |x| x + k, 1));
}

pub fn s_u7() {
    let k = source_string(7);
    sink_string(7, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u8() {
    let k = source(8);
    sink(8, crate::u0000::apply(&move |x| x + k, 1));
}

pub fn s_u8() {
    let k = source_string(8);
    sink_string(8, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u9() {
    let k = source(9);
    sink(9, crate::u0000::apply(&move |x| x + k, 1));
}

pub fn s_u9() {
    let k = source_string(9);
    sink_string(9, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}
