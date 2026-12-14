use crate::rt::{p, t};
trait Named {
    fn name(&self) -> i32;
}

struct Dog;

trait Loud {
    fn volume(&self) -> i32;
}

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:13:8 name");
        t(5);
        1
    }
}

impl Loud for Dog {
    fn volume(&self) -> i32 {
        let _a = p("fixture.rs:21:8 volume");
        t(6);
        2
    }
}

// A type parameter with two trait bounds: both traits' methods can be called on it.
fn both<T: Named + Loud>(x: &T) -> i32 {
    let _a = p("fixture.rs:29:4 both");
    t(7);
    let n = x.name();
    n + x.volume()
}

pub fn fixture() {
    let _a = p("fixture.rs:36:8 fixture");
    t(1);
    let v = both(&Dog);
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlMix { fn fl_mix(self, o: Self) -> Self; }
impl FlMix for i64 {
    fn fl_mix(self, o: i64) -> i64 {
        let _a = p("fixture.rs:50:8 FlMix::fl_mix");
        self - o
    }
}
impl FlMix for String {
    fn fl_mix(self, o: String) -> String {
        let _a = p("fixture.rs:56:8 FlMix::fl_mix");
        format!("{}{}", self, o)
    }
}

trait FlN<T> { fn fl_n(&self) -> T; }
trait FlLoud<T> { fn fl_l(&self) -> T; }
struct FlDog<T> { v: T, w: T }
impl<T: Clone> FlN<T> for FlDog<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:66:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<T: Clone> FlLoud<T> for FlDog<T> {
    fn fl_l(&self) -> T {
        let _a = p("fixture.rs:72:8 FlDog::fl_l");
        self.w.clone()
    }
}
fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
    let _a = p("fixture.rs:77:4 fl_both");
    let a = x.fl_n();
    let b = x.fl_l();
    a.fl_mix(b)
}

pub fn flow_first_bound() {
    let _a = p("fixture.rs:84:8 flow_first_bound");
    let a: i64 = source();
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn flow_second_bound() {
    let _a = p("fixture.rs:94:8 flow_second_bound");
    let a: i64 = 10;
    let b: i64 = source();
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn flow_first_bound_string() {
    let _a = p("fixture.rs:104:8 flow_first_bound_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = "c30".to_string();
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn flow_second_bound_string() {
    let _a = p("fixture.rs:114:8 flow_second_bound_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let dog = FlDog { v: a, w: b };
    let u: String = "c30".to_string();
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:124:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = source();
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:134:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = source_string();
    let r = fl_both(&dog);
    sink_string(r);
}
