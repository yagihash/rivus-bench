use crate::*;

pub struct Expr0 {
    pub kind: i64,
    pub val: i64,
    pub l: Option<Box<Expr0>>,
    pub r: Option<Box<Expr0>>,
}

pub trait Visitor0 {
    fn lit(&self, v: i64) -> i64;
    fn bin(&self, a: i64, b: i64) -> i64;
}

pub fn accept0(e: Option<&Expr0>, v: &dyn Visitor0) -> i64 {
    let Some(e) = e else {
        return 2;
    };
    if e.kind == 0 {
        return v.lit(e.val);
    }
    v.bin(accept0(e.l.as_deref(), v), accept0(e.r.as_deref(), v))
}

pub fn pass0(x: i64) -> i64 {
    fn id(v: i64) -> i64 {
        v
    }
    id(x)
}

pub fn s_pass0(x: String) -> String {
    fn id(v: String) -> String {
        v
    }
    id(x)
}

pub fn store1(x: i64) -> i64 {
    let mut st: Vec<i64> = Vec::new();
    while st.len() < 2 {
        st.push(x.clone());
    }
    st.pop().unwrap()
}

pub fn s_store1(x: String) -> String {
    let mut st: Vec<String> = Vec::new();
    while st.len() < 2 {
        st.push(x.clone());
    }
    st.pop().unwrap()
}
