use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    r
}

pub fn flow_select_call() {
    let _a = p("fixture.rs:33:8 flow_select_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_select_generic() {
    let _a = p("fixture.rs:40:8 flow_select_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    r
}

pub fn flow_select_file() {
    let _a = p("fixture.rs:66:8 flow_select_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_select_pkg() {
    let _a = p("fixture.rs:73:8 flow_select_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_select_closure() {
    let _a = p("fixture.rs:80:8 flow_select_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:83:18 closure");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:111:8 CtxImplI::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        r
    }
}

pub fn flow_select_iface() {
    let _a = p("fixture.rs:130:8 flow_select_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:143:8 CtxBoxI::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        self.f = r;
    }
}

pub fn flow_select_field() {
    let _a = p("fixture.rs:162:8 flow_select_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:171:8 ctx_elem_i");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    [r]
}

pub fn flow_select_elem() {
    let _a = p("fixture.rs:189:8 flow_select_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:197:8 ctx_out_i");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    *ctx_o = r;
}

pub fn flow_select_ref() {
    let _a = p("fixture.rs:215:8 flow_select_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:224:8 ctx_call_c");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    r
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
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    r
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
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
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
        let _a = p("fixture.rs:320:8 CtxImplC::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        r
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
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        self.f = r;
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
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    [r]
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
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:424:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
