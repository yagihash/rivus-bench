use crate::hub::{Hub, S_Hub};

pub fn stir0(h: &Hub, x: i64) {
    h.swap(0, 1);
    h.fire(0, x);
    h.swap(0, 1);
    h.all(x);
    h.swap(1, 2);
    h.fire(1, x);
    h.swap(1, 2);
    h.all(x);
}

pub fn s_stir0(h: &S_Hub, x: &String) {
    h.swap(0, 1);
    h.fire(0, x.clone());
    h.swap(0, 1);
    h.all(x.clone());
    h.swap(1, 2);
    h.fire(1, x.clone());
    h.swap(1, 2);
    h.all(x.clone());
}
