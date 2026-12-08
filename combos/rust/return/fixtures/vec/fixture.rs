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
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:21:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    c
}

pub fn flow_vec_clone_call() {
    let _a = p("fixture.rs:33:8 flow_vec_clone_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_vec_clone_generic() {
    let _a = p("fixture.rs:40:8 flow_vec_clone_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:54:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    c
}

pub fn flow_vec_clone_file() {
    let _a = p("fixture.rs:66:8 flow_vec_clone_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_vec_clone_pkg() {
    let _a = p("fixture.rs:73:8 flow_vec_clone_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_vec_clone_closure() {
    let _a = p("fixture.rs:80:8 flow_vec_clone_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:83:18 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:89:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        c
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
        let _a = p("fixture.rs:111:8 CtxImplE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:117:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        c
    }
}

pub fn flow_vec_clone_iface() {
    let _a = p("fixture.rs:130:8 flow_vec_clone_iface");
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
        let _a = p("fixture.rs:143:8 CtxBoxE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:149:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        self.f = c;
    }
}

pub fn flow_vec_clone_field() {
    let _a = p("fixture.rs:162:8 flow_vec_clone_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:171:8 ctx_elem_e");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:177:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    [c]
}

pub fn flow_vec_clone_elem() {
    let _a = p("fixture.rs:189:8 flow_vec_clone_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:197:8 ctx_out_e");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:203:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    *ctx_o = c;
}

pub fn flow_vec_clone_ref() {
    let _a = p("fixture.rs:215:8 flow_vec_clone_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:224:8 ctx_call_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:230:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    c
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:242:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:249:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:256:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:263:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    c
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:275:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:282:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:289:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:292:18 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:298:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        c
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
        let _a = p("fixture.rs:320:8 CtxImplC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:326:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        c
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:339:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:352:8 CtxBoxC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:358:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        self.f = c;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:371:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:380:8 ctx_elem_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:386:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    [c]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:398:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:406:8 ctx_out_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:412:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    *ctx_o = c;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:424:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
