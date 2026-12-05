use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // The closures are run by std. map and filter are lazy: they run when count drives the iteration, one element at a
    // time through both, so the marks alternate. fold and for_each run theirs themselves.
    let v = vec![1, 2, 3];
    let it = v.iter();
    let mapped = it.map(|x| {
        let _a = p("fixture.rs:10:25 closure");
        t(2);
        x + 1
    });
    let kept = mapped.filter(|x| {
        let _a = p("fixture.rs:15:30 closure");
        t(3);
        if d() {
            t(4);
        }
        *x > 2
    });
    let n = kept.count();
    t(100 + n as i32);
    let w = vec![4, 5];
    let wi = w.iter();
    let total = wi.fold(0, |acc, x| {
        let _a = p("fixture.rs:27:28 closure");
        t(5);
        acc + x
    });
    t(200 + total);
    let wj = w.iter();
    wj.for_each(|x| {
        let _a = p("fixture.rs:34:17 closure");
        t(6);
    });
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_item_first() {
    let _a = p("fixture.rs:45:8 flow_item_first");
    let items: [i64; 2] = [source(), 30];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:50:26 closure");
        **x > 10
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:54:27 closure");
        *x + 1
    });
    let total = mapped.fold(0, |acc, x| {
        let _a = p("fixture.rs:58:32 closure");
        acc + x
    });
    sink(total);
}

pub fn flow_item_second() {
    let _a = p("fixture.rs:65:8 flow_item_second");
    let items: [i64; 2] = [20, source()];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:70:26 closure");
        **x > 10
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:74:27 closure");
        *x + 1
    });
    let total = mapped.fold(0, |acc, x| {
        let _a = p("fixture.rs:78:32 closure");
        acc + x
    });
    sink(total);
}

pub fn flow_filter_threshold() {
    let _a = p("fixture.rs:85:8 flow_filter_threshold");
    let items: [i64; 2] = [20, 30];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:90:26 closure");
        **x > source()
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:94:27 closure");
        *x + 1
    });
    let total = mapped.fold(0, |acc, x| {
        let _a = p("fixture.rs:98:32 closure");
        acc + x
    });
    sink(total);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:105:8 ctrl_1");
    let items: [i64; 2] = [20, 30];
    let u: i64 = source();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:110:26 closure");
        **x > 10
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:114:27 closure");
        *x + 1
    });
    let total = mapped.fold(0, |acc, x| {
        let _a = p("fixture.rs:118:32 closure");
        acc + x
    });
    sink(total);
}
