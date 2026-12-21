use crate::*;

pub fn store_other4(x: i64) -> i64 {
    let mut st: Vec<i64> = vec![x];
    st.push(14);
    st.pop().unwrap()
}

pub fn s_store_other4(x: String) -> String {
    let mut st: Vec<String> = vec![x];
    st.push(String::from("k4"));
    st.pop().unwrap()
}

pub fn cb_const5(x: i64, f: &dyn Fn(i64)) {
    let st: Vec<i64> = vec![x, 15];
    f(st[1].clone());
}

pub fn s_cb_const5(x: String, f: &dyn Fn(String)) {
    let st: Vec<String> = vec![x, String::from("k5")];
    f(st[1].clone());
}
