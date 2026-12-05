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
