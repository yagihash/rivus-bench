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
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:31:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:42:8 flow_receiver_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:49:8 flow_receiver_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:56:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:73:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_receiver_file() {
    let _a = p("fixture.rs:84:8 flow_receiver_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:91:8 flow_receiver_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:98:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:101:18 closure");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:117:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        r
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
        let _a = p("fixture.rs:138:8 CtxImplE::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:154:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        r
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:166:8 flow_receiver_iface");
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
        let _a = p("fixture.rs:179:8 CtxBoxE::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:195:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        self.f = r;
    }
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:207:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:216:8 ctx_elem_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:232:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    [r]
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:243:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:251:8 ctx_out_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:267:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    *ctx_o = r;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:278:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:287:8 ctx_call_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:303:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:314:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:321:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:328:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:345:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:356:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:363:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:370:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:373:18 closure");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:389:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        r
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
        let _a = p("fixture.rs:410:8 CtxImplC::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:426:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:438:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:451:8 CtxBoxC::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:467:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:479:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:488:8 ctx_elem_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:504:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:515:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:523:8 ctx_out_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:539:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:550:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
