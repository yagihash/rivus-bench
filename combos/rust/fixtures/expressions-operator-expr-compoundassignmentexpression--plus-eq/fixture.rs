use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:23:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:28:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:35:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:40:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:49:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:67:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:73:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:79:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:88:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:93:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:100:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:105:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:114:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:132:8 flow_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:138:8 flow_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:144:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:147:18 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:155:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:160:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:167:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:172:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:181:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = 20;
        let _k = 30;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink(o);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:208:8 CtxImplE::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:216:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:221:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:228:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:233:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:242:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = 20;
        let _k = 30;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink(o);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:261:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:272:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:284:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:289:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:296:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:301:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:310:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:328:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:339:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:344:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:351:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:356:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:365:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:383:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:388:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:400:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:405:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:412:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:417:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:426:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:444:8 ctx_call_c");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:452:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:457:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:464:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:469:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:478:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = ctx_src;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:496:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:502:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:508:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:517:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:522:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:529:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:534:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:543:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = ctx_src;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:561:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:567:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:573:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:576:18 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:584:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:589:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:596:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:601:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:610:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = 10;
        let y: i64 = 20;
        let _k = ctx_src;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink(o);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:637:8 CtxImplC::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:645:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:650:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:657:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:662:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:671:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = 10;
        let y: i64 = 20;
        let _k = ctx_src;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink(o);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:690:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:701:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:713:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:718:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:725:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:730:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:739:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = ctx_src;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:757:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:768:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:773:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:780:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:785:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:794:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = ctx_src;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:812:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:817:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:829:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:834:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:841:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:846:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:855:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = ctx_src;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:873:8 ctx_call_se");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:881:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:886:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:893:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:898:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:907:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = ctx_src;
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn flow_left_string_call() {
    let _a = p("fixture.rs:925:8 flow_left_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_left_string_generic() {
    let _a = p("fixture.rs:931:8 flow_left_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:937:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:946:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:951:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:958:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:963:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:972:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = ctx_src;
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn flow_left_string_file() {
    let _a = p("fixture.rs:990:8 flow_left_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_left_string_pkg() {
    let _a = p("fixture.rs:996:8 flow_left_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_left_string_closure() {
    let _a = p("fixture.rs:1002:8 flow_left_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1005:18 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:1013:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1018:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:1025:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1030:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:1039:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: String = ctx_src;
        let y: String = "c20".to_string();
        let _k = "c30".to_string();
        x += &y;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink_string(o);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1066:8 CtxImplSE::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:1074:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1079:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:1086:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1091:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:1100:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: String = ctx_src;
        let y: String = "c20".to_string();
        let _k = "c30".to_string();
        x += &y;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink_string(o);
    }
}

pub fn flow_left_string_iface() {
    let _a = p("fixture.rs:1119:8 flow_left_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_left_string_field() {
    let _a = p("fixture.rs:1130:8 flow_left_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1142:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1147:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1154:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1159:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1168:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = ctx_src;
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn flow_left_string_elem() {
    let _a = p("fixture.rs:1186:8 flow_left_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1197:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1202:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1209:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1214:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1223:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = ctx_src;
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1241:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_left_string_ref() {
    let _a = p("fixture.rs:1246:8 flow_left_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1258:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1263:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1270:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1275:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1284:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = ctx_src;
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1302:8 ctx_call_sc");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1310:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1315:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1322:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1327:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1336:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = ctx_src;
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1354:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1360:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1366:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1375:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1380:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1387:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1392:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1401:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = ctx_src;
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1419:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1425:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1431:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1434:18 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:1442:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1447:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:1454:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1459:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:1468:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: String = "c10".to_string();
        let y: String = "c20".to_string();
        let _k = ctx_src;
        x += &y;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink_string(o);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1495:8 CtxImplSC::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:1503:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1508:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:1515:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1520:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:1529:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: String = "c10".to_string();
        let y: String = "c20".to_string();
        let _k = ctx_src;
        x += &y;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        sink_string(o);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1548:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1559:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1571:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1576:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1583:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1588:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1597:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = ctx_src;
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1615:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1626:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1631:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1638:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1643:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1652:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = ctx_src;
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1670:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1675:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:1687:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1692:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:1699:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1704:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:1713:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = ctx_src;
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}
