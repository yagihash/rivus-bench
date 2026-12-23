use crate::bench::{sink, source, sink_string, source_string};

pub fn u0() {
    let held = source(0);
    sink(0, wraplib::wrap12(Box::new(move || held)));
    sink(1, wraplib::wrap12(Box::new(|| 1)));
}

pub fn s_u0() {
    let held = source_string(0);
    sink_string(0, &wraplib::s_wrap12(Box::new(move || held.clone())));
    sink_string(1, &wraplib::s_wrap12(Box::new(|| "a".to_string())));
}
