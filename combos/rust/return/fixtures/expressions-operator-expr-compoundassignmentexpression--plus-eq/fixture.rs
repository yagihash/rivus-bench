use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    o
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:67:8 flow_left_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:74:8 flow_left_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:81:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:90:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:95:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:102:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:107:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:116:12 add_assign");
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
    o
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:134:8 flow_left_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:141:8 flow_left_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:148:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:151:18 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:159:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:164:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:171:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:176:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:185:16 add_assign");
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
        o
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:213:8 CtxImplE::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:221:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:226:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:233:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:238:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:247:16 add_assign");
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
        o
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:266:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:279:8 CtxBoxE::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:287:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:292:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:299:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:304:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:313:16 add_assign");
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
        self.f = o;
    }
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:332:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:341:8 ctx_elem_e");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:349:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:354:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:361:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:366:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:375:12 add_assign");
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
    [o]
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:393:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:401:8 ctx_out_e");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:409:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:414:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:421:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:426:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:435:12 add_assign");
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
    *ctx_o = o;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:453:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:462:8 ctx_call_c");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:470:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:475:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:482:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:487:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:496:12 add_assign");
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
    o
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:514:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:521:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:528:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:537:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:542:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:549:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:554:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:563:12 add_assign");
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
    o
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:581:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:588:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:595:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:598:18 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:606:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:611:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:618:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:623:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:632:16 add_assign");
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
        o
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:660:8 CtxImplC::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:668:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:673:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:680:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:685:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:694:16 add_assign");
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
        o
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:713:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:726:8 CtxBoxC::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:734:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:739:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:746:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:751:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:760:16 add_assign");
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
        self.f = o;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:779:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:788:8 ctx_elem_c");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:796:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:801:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:808:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:813:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:822:12 add_assign");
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
    [o]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:840:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:848:8 ctx_out_c");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("fixture.rs:856:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:861:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("fixture.rs:868:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:873:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("fixture.rs:882:12 add_assign");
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
    *ctx_o = o;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:900:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
