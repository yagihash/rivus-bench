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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_item_first() {
    let _a = p("fixture.rs:45:8 flow_item_first");
    let i1: i64 = source();
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:52:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:56:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:61:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_second() {
    let _a = p("fixture.rs:68:8 flow_item_second");
    let i1: i64 = 20;
    let i2: i64 = source();
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:75:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:79:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:84:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold() {
    let _a = p("fixture.rs:91:8 flow_filter_threshold");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:98:26 closure");
        source() < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:102:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:107:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_string() {
    let _a = p("fixture.rs:114:8 flow_item_first_string");
    let i1: String = source_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:121:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:125:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:130:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_item_second_string() {
    let _a = p("fixture.rs:137:8 flow_item_second_string");
    let i1: String = "c20".to_string();
    let i2: String = source_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:144:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:148:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:153:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_filter_threshold_string() {
    let _a = p("fixture.rs:160:8 flow_filter_threshold_string");
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:167:26 closure");
        source() < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:171:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:176:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:183:8 ctrl_1");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = source();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:190:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:194:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:199:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:206:8 ctrl_2");
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = source_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:213:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:217:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:222:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}
