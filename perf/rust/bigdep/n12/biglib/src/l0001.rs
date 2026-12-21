use crate::*;

pub fn fold0(e: Option<&Expr0>) -> Option<Box<Expr0>> {
    let e = e?;
    if let (1, Some(l), Some(r)) = (e.kind, e.l.as_deref(), e.r.as_deref()) {
        if l.kind == 0 && r.kind == 0 {
            return Some(Box::new(Expr0 { kind: 0, val: l.val + r.val, l: None, r: None }));
        }
    }
    Some(Box::new(Expr0 { kind: e.kind, val: e.val, l: fold0(e.l.as_deref()), r: fold0(e.r.as_deref()) }))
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

pub fn cb2(x: i64, f: &dyn Fn(i64)) {
    fn id(v: i64) -> i64 {
        v
    }
    f(id(x));
}

pub fn s_cb2(x: String, f: &dyn Fn(String)) {
    fn id(v: String) -> String {
        v
    }
    f(id(x));
}

pub fn drop3(_x: i64) -> i64 {
    13
}

pub fn s_drop3(_x: String) -> String {
    String::from("k3")
}
