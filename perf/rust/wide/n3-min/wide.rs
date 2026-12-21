pub struct W0 {
    pub a0: i64,
    pub a1: i64,
}

pub fn new_wide() -> W0 {
    let w0 = W0 { a0: 0, a1: 0 };
    w0
}

pub fn set_0(mut w: W0, v: i64) -> W0 {
    w.a0 = v;
    w
}

pub fn get_0(w: &W0) -> i64 { w.a0 }

pub fn set_1(mut w: W0, v: i64) -> W0 {
    w.a1 = v;
    w
}

pub fn get_1(w: &W0) -> i64 { w.a1 }

pub fn hop0(w: W0) -> W0 { w }

pub struct s_W0 {
    pub a0: String,
    pub a1: String,
}

pub fn s_new_wide() -> s_W0 {
    let w0 = s_W0 { a0: String::new(), a1: String::new() };
    w0
}

pub fn s_set_0(mut w: s_W0, v: String) -> s_W0 {
    w.a0 = v;
    w
}

pub fn s_get_0(w: &s_W0) -> String { w.a0.clone() }

pub fn s_set_1(mut w: s_W0, v: String) -> s_W0 {
    w.a1 = v;
    w
}

pub fn s_get_1(w: &s_W0) -> String { w.a1.clone() }

pub fn s_hop0(w: s_W0) -> s_W0 { w }
