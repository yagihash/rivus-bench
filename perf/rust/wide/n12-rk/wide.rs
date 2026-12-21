pub struct W0 {
    pub a0: i64,
    pub a1: i64,
    pub a2: i64,
    pub a3: i64,
    pub a4: i64,
    pub a5: i64,
    pub a6: i64,
    pub a7: i64,
    pub next: Box<W1>,
}

pub struct W1 {
    pub a0: i64,
    pub a1: i64,
    pub a2: i64,
    pub a3: i64,
    pub a4: i64,
    pub a5: i64,
    pub a6: i64,
    pub a7: i64,
    pub next: Box<W2>,
}

pub struct W2 {
    pub a0: i64,
    pub a1: i64,
    pub a2: i64,
    pub a3: i64,
    pub a4: i64,
    pub a5: i64,
    pub a6: i64,
    pub a7: i64,
}

pub fn new_wide() -> W0 {
    let w2 = W2 { a0: 0, a1: 0, a2: 0, a3: 0, a4: 0, a5: 0, a6: 0, a7: 0 };
    let w1 = W1 { a0: 0, a1: 0, a2: 0, a3: 0, a4: 0, a5: 0, a6: 0, a7: 0, next: Box::new(w2) };
    let w0 = W0 { a0: 0, a1: 0, a2: 0, a3: 0, a4: 0, a5: 0, a6: 0, a7: 0, next: Box::new(w1) };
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

pub fn set_2(mut w: W0, v: i64) -> W0 {
    w.a2 = v;
    w
}

pub fn get_2(w: &W0) -> i64 { w.a2 }

pub fn set_3(mut w: W0, v: i64) -> W0 {
    w.a3 = v;
    w
}

pub fn get_3(w: &W0) -> i64 { w.a3 }

pub fn set_4(mut w: W0, v: i64) -> W0 {
    w.a4 = v;
    w
}

pub fn get_4(w: &W0) -> i64 { w.a4 }

pub fn set_5(mut w: W0, v: i64) -> W0 {
    w.a5 = v;
    w
}

pub fn get_5(w: &W0) -> i64 { w.a5 }

pub fn set_6(mut w: W0, v: i64) -> W0 {
    w.a6 = v;
    w
}

pub fn get_6(w: &W0) -> i64 { w.a6 }

pub fn set_7(mut w: W0, v: i64) -> W0 {
    w.a7 = v;
    w
}

pub fn get_7(w: &W0) -> i64 { w.a7 }

pub fn set_8(mut w: W0, v: i64) -> W0 {
    w.next.a0 = v;
    w
}

pub fn get_8(w: &W0) -> i64 { w.next.a0 }

pub fn set_9(mut w: W0, v: i64) -> W0 {
    w.next.a1 = v;
    w
}

pub fn get_9(w: &W0) -> i64 { w.next.a1 }

pub fn set_10(mut w: W0, v: i64) -> W0 {
    w.next.a2 = v;
    w
}

pub fn get_10(w: &W0) -> i64 { w.next.a2 }

pub fn set_11(mut w: W0, v: i64) -> W0 {
    w.next.a3 = v;
    w
}

pub fn get_11(w: &W0) -> i64 { w.next.a3 }

pub fn set_12(mut w: W0, v: i64) -> W0 {
    w.next.a4 = v;
    w
}

pub fn get_12(w: &W0) -> i64 { w.next.a4 }

pub fn set_13(mut w: W0, v: i64) -> W0 {
    w.next.a5 = v;
    w
}

pub fn get_13(w: &W0) -> i64 { w.next.a5 }

pub fn set_14(mut w: W0, v: i64) -> W0 {
    w.next.a6 = v;
    w
}

pub fn get_14(w: &W0) -> i64 { w.next.a6 }

pub fn set_15(mut w: W0, v: i64) -> W0 {
    w.next.a7 = v;
    w
}

pub fn get_15(w: &W0) -> i64 { w.next.a7 }

pub fn set_16(mut w: W0, v: i64) -> W0 {
    w.next.next.a0 = v;
    w
}

pub fn get_16(w: &W0) -> i64 { w.next.next.a0 }

pub fn set_17(mut w: W0, v: i64) -> W0 {
    w.next.next.a1 = v;
    w
}

pub fn get_17(w: &W0) -> i64 { w.next.next.a1 }

pub fn set_18(mut w: W0, v: i64) -> W0 {
    w.next.next.a2 = v;
    w
}

pub fn get_18(w: &W0) -> i64 { w.next.next.a2 }

pub fn set_19(mut w: W0, v: i64) -> W0 {
    w.next.next.a3 = v;
    w
}

pub fn get_19(w: &W0) -> i64 { w.next.next.a3 }

pub fn set_20(mut w: W0, v: i64) -> W0 {
    w.next.next.a4 = v;
    w
}

pub fn get_20(w: &W0) -> i64 { w.next.next.a4 }

pub fn set_21(mut w: W0, v: i64) -> W0 {
    w.next.next.a5 = v;
    w
}

pub fn get_21(w: &W0) -> i64 { w.next.next.a5 }

pub fn set_22(mut w: W0, v: i64) -> W0 {
    w.next.next.a6 = v;
    w
}

pub fn get_22(w: &W0) -> i64 { w.next.next.a6 }

pub fn set_23(mut w: W0, v: i64) -> W0 {
    w.next.next.a7 = v;
    w
}

pub fn get_23(w: &W0) -> i64 { w.next.next.a7 }

pub fn rebuild0(w: W0) -> W0 {
    let w1 = &w.next;
    let w2 = &w1.next;
    let n2 = W2 {
        a0: w2.a0,
        a1: w2.a1,
        a2: w2.a2,
        a3: w2.a3,
        a4: w2.a4,
        a5: w2.a5,
        a6: w2.a6,
        a7: w2.a7,
    };
    let n1 = W1 {
        a0: w1.a0,
        a1: w1.a1,
        a2: w1.a2,
        a3: w1.a3,
        a4: w1.a4,
        a5: w1.a5,
        a6: w1.a6,
        a7: w1.a7,
        next: Box::new(n2),
    };
    let n0 = W0 {
        a0: w.a0,
        a1: w.a1,
        a2: w.a2,
        a3: w.a3,
        a4: w.a4,
        a5: w.a5,
        a6: w.a6,
        a7: w.a7,
        next: Box::new(n1),
    };
    rebuild1(n0)
}

pub fn rebuild1(w: W0) -> W0 {
    let w1 = &w.next;
    let w2 = &w1.next;
    let n2 = W2 {
        a0: w2.a0,
        a1: w2.a1,
        a2: w2.a2,
        a3: w2.a3,
        a4: w2.a4,
        a5: w2.a5,
        a6: w2.a6,
        a7: w2.a7,
    };
    let n1 = W1 {
        a0: w1.a0,
        a1: w1.a1,
        a2: w1.a2,
        a3: w1.a3,
        a4: w1.a4,
        a5: w1.a5,
        a6: w1.a6,
        a7: w1.a7,
        next: Box::new(n2),
    };
    let n0 = W0 {
        a0: w.a0,
        a1: w.a1,
        a2: w.a2,
        a3: w.a3,
        a4: w.a4,
        a5: w.a5,
        a6: w.a6,
        a7: w.a7,
        next: Box::new(n1),
    };
    n0
}

pub fn hop0(w: W0) -> W0 { hop1(w) }

pub fn hop1(w: W0) -> W0 { hop2(w) }

pub fn hop2(w: W0) -> W0 { hop3(w) }

pub fn hop3(w: W0) -> W0 { w }

pub struct s_W0 {
    pub a0: String,
    pub a1: String,
    pub a2: String,
    pub a3: String,
    pub a4: String,
    pub a5: String,
    pub a6: String,
    pub a7: String,
    pub next: Box<s_W1>,
}

pub struct s_W1 {
    pub a0: String,
    pub a1: String,
    pub a2: String,
    pub a3: String,
    pub a4: String,
    pub a5: String,
    pub a6: String,
    pub a7: String,
    pub next: Box<s_W2>,
}

pub struct s_W2 {
    pub a0: String,
    pub a1: String,
    pub a2: String,
    pub a3: String,
    pub a4: String,
    pub a5: String,
    pub a6: String,
    pub a7: String,
}

pub fn s_new_wide() -> s_W0 {
    let w2 = s_W2 { a0: String::new(), a1: String::new(), a2: String::new(), a3: String::new(), a4: String::new(), a5: String::new(), a6: String::new(), a7: String::new() };
    let w1 = s_W1 { a0: String::new(), a1: String::new(), a2: String::new(), a3: String::new(), a4: String::new(), a5: String::new(), a6: String::new(), a7: String::new(), next: Box::new(w2) };
    let w0 = s_W0 { a0: String::new(), a1: String::new(), a2: String::new(), a3: String::new(), a4: String::new(), a5: String::new(), a6: String::new(), a7: String::new(), next: Box::new(w1) };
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

pub fn s_set_2(mut w: s_W0, v: String) -> s_W0 {
    w.a2 = v;
    w
}

pub fn s_get_2(w: &s_W0) -> String { w.a2.clone() }

pub fn s_set_3(mut w: s_W0, v: String) -> s_W0 {
    w.a3 = v;
    w
}

pub fn s_get_3(w: &s_W0) -> String { w.a3.clone() }

pub fn s_set_4(mut w: s_W0, v: String) -> s_W0 {
    w.a4 = v;
    w
}

pub fn s_get_4(w: &s_W0) -> String { w.a4.clone() }

pub fn s_set_5(mut w: s_W0, v: String) -> s_W0 {
    w.a5 = v;
    w
}

pub fn s_get_5(w: &s_W0) -> String { w.a5.clone() }

pub fn s_set_6(mut w: s_W0, v: String) -> s_W0 {
    w.a6 = v;
    w
}

pub fn s_get_6(w: &s_W0) -> String { w.a6.clone() }

pub fn s_set_7(mut w: s_W0, v: String) -> s_W0 {
    w.a7 = v;
    w
}

pub fn s_get_7(w: &s_W0) -> String { w.a7.clone() }

pub fn s_set_8(mut w: s_W0, v: String) -> s_W0 {
    w.next.a0 = v;
    w
}

pub fn s_get_8(w: &s_W0) -> String { w.next.a0.clone() }

pub fn s_set_9(mut w: s_W0, v: String) -> s_W0 {
    w.next.a1 = v;
    w
}

pub fn s_get_9(w: &s_W0) -> String { w.next.a1.clone() }

pub fn s_set_10(mut w: s_W0, v: String) -> s_W0 {
    w.next.a2 = v;
    w
}

pub fn s_get_10(w: &s_W0) -> String { w.next.a2.clone() }

pub fn s_set_11(mut w: s_W0, v: String) -> s_W0 {
    w.next.a3 = v;
    w
}

pub fn s_get_11(w: &s_W0) -> String { w.next.a3.clone() }

pub fn s_set_12(mut w: s_W0, v: String) -> s_W0 {
    w.next.a4 = v;
    w
}

pub fn s_get_12(w: &s_W0) -> String { w.next.a4.clone() }

pub fn s_set_13(mut w: s_W0, v: String) -> s_W0 {
    w.next.a5 = v;
    w
}

pub fn s_get_13(w: &s_W0) -> String { w.next.a5.clone() }

pub fn s_set_14(mut w: s_W0, v: String) -> s_W0 {
    w.next.a6 = v;
    w
}

pub fn s_get_14(w: &s_W0) -> String { w.next.a6.clone() }

pub fn s_set_15(mut w: s_W0, v: String) -> s_W0 {
    w.next.a7 = v;
    w
}

pub fn s_get_15(w: &s_W0) -> String { w.next.a7.clone() }

pub fn s_set_16(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a0 = v;
    w
}

pub fn s_get_16(w: &s_W0) -> String { w.next.next.a0.clone() }

pub fn s_set_17(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a1 = v;
    w
}

pub fn s_get_17(w: &s_W0) -> String { w.next.next.a1.clone() }

pub fn s_set_18(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a2 = v;
    w
}

pub fn s_get_18(w: &s_W0) -> String { w.next.next.a2.clone() }

pub fn s_set_19(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a3 = v;
    w
}

pub fn s_get_19(w: &s_W0) -> String { w.next.next.a3.clone() }

pub fn s_set_20(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a4 = v;
    w
}

pub fn s_get_20(w: &s_W0) -> String { w.next.next.a4.clone() }

pub fn s_set_21(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a5 = v;
    w
}

pub fn s_get_21(w: &s_W0) -> String { w.next.next.a5.clone() }

pub fn s_set_22(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a6 = v;
    w
}

pub fn s_get_22(w: &s_W0) -> String { w.next.next.a6.clone() }

pub fn s_set_23(mut w: s_W0, v: String) -> s_W0 {
    w.next.next.a7 = v;
    w
}

pub fn s_get_23(w: &s_W0) -> String { w.next.next.a7.clone() }

pub fn s_rebuild0(w: s_W0) -> s_W0 {
    let w1 = &w.next;
    let w2 = &w1.next;
    let n2 = s_W2 {
        a0: w2.a0.clone(),
        a1: w2.a1.clone(),
        a2: w2.a2.clone(),
        a3: w2.a3.clone(),
        a4: w2.a4.clone(),
        a5: w2.a5.clone(),
        a6: w2.a6.clone(),
        a7: w2.a7.clone(),
    };
    let n1 = s_W1 {
        a0: w1.a0.clone(),
        a1: w1.a1.clone(),
        a2: w1.a2.clone(),
        a3: w1.a3.clone(),
        a4: w1.a4.clone(),
        a5: w1.a5.clone(),
        a6: w1.a6.clone(),
        a7: w1.a7.clone(),
        next: Box::new(n2),
    };
    let n0 = s_W0 {
        a0: w.a0.clone(),
        a1: w.a1.clone(),
        a2: w.a2.clone(),
        a3: w.a3.clone(),
        a4: w.a4.clone(),
        a5: w.a5.clone(),
        a6: w.a6.clone(),
        a7: w.a7.clone(),
        next: Box::new(n1),
    };
    s_rebuild1(n0)
}

pub fn s_rebuild1(w: s_W0) -> s_W0 {
    let w1 = &w.next;
    let w2 = &w1.next;
    let n2 = s_W2 {
        a0: w2.a0.clone(),
        a1: w2.a1.clone(),
        a2: w2.a2.clone(),
        a3: w2.a3.clone(),
        a4: w2.a4.clone(),
        a5: w2.a5.clone(),
        a6: w2.a6.clone(),
        a7: w2.a7.clone(),
    };
    let n1 = s_W1 {
        a0: w1.a0.clone(),
        a1: w1.a1.clone(),
        a2: w1.a2.clone(),
        a3: w1.a3.clone(),
        a4: w1.a4.clone(),
        a5: w1.a5.clone(),
        a6: w1.a6.clone(),
        a7: w1.a7.clone(),
        next: Box::new(n2),
    };
    let n0 = s_W0 {
        a0: w.a0.clone(),
        a1: w.a1.clone(),
        a2: w.a2.clone(),
        a3: w.a3.clone(),
        a4: w.a4.clone(),
        a5: w.a5.clone(),
        a6: w.a6.clone(),
        a7: w.a7.clone(),
        next: Box::new(n1),
    };
    n0
}

pub fn s_hop0(w: s_W0) -> s_W0 { s_hop1(w) }

pub fn s_hop1(w: s_W0) -> s_W0 { s_hop2(w) }

pub fn s_hop2(w: s_W0) -> s_W0 { s_hop3(w) }

pub fn s_hop3(w: s_W0) -> s_W0 { w }
