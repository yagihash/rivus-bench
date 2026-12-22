use crate::hub::{Hub, S_Hub};

pub fn stir0(h: &Hub, x: i64) {
    h.fire(0, x);
}

pub fn s_stir0(h: &S_Hub, x: &String) {
    h.fire(0, x.clone());
}
