use crate::bench::{sink, source, sink_string, source_string};

pub fn u10() {
    let k = source(10);
    sink(10, crate::u0000::apply(&move |x| x + k, 0));
}

pub fn s_u10() {
    let k = source_string(10);
    sink_string(10, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}

pub fn u11() {
    let k = source(11);
    sink(11, crate::u0000::apply(&move |x| x + k, 0));
}

pub fn s_u11() {
    let k = source_string(11);
    sink_string(11, &crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string()));
}
