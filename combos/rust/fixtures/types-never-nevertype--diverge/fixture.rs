use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:17:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:23:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_call() {
    let _a = p("fixture.rs:34:8 flow_unwind_drop_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_unwind_drop_generic() {
    let _a = p("fixture.rs:40:8 flow_unwind_drop_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:49:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:55:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_file() {
    let _a = p("fixture.rs:66:8 flow_unwind_drop_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_unwind_drop_pkg() {
    let _a = p("fixture.rs:72:8 flow_unwind_drop_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_unwind_drop_closure() {
    let _a = p("fixture.rs:78:8 flow_unwind_drop_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:81:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:83:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:89:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:109:8 CtxImplI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:111:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:117:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_iface() {
    let _a = p("fixture.rs:129:8 flow_unwind_drop_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_unwind_drop_field() {
    let _a = p("fixture.rs:140:8 flow_unwind_drop_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:146:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:152:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_elem() {
    let _a = p("fixture.rs:163:8 flow_unwind_drop_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:168:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:174:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:185:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_unwind_drop_ref() {
    let _a = p("fixture.rs:190:8 flow_unwind_drop_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:196:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:202:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:213:8 ctx_call_c");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:215:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:221:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:232:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:238:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:244:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:247:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:253:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:264:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:270:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:279:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:281:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:287:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:307:8 CtxImplC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:309:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:315:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:327:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:338:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:344:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:350:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:361:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:366:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:372:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:383:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:388:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:394:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:400:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:411:8 ctx_call_si");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:413:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:419:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_call() {
    let _a = p("fixture.rs:430:8 flow_unwind_drop_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_unwind_drop_string_generic() {
    let _a = p("fixture.rs:436:8 flow_unwind_drop_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:442:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:445:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:451:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_file() {
    let _a = p("fixture.rs:462:8 flow_unwind_drop_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_unwind_drop_string_pkg() {
    let _a = p("fixture.rs:468:8 flow_unwind_drop_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_unwind_drop_string_closure() {
    let _a = p("fixture.rs:474:8 flow_unwind_drop_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:477:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:479:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:485:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:505:8 CtxImplSI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:507:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:513:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_string_iface() {
    let _a = p("fixture.rs:525:8 flow_unwind_drop_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_unwind_drop_string_field() {
    let _a = p("fixture.rs:536:8 flow_unwind_drop_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:542:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:548:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_elem() {
    let _a = p("fixture.rs:559:8 flow_unwind_drop_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:564:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:570:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:581:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_unwind_drop_string_ref() {
    let _a = p("fixture.rs:586:8 flow_unwind_drop_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:592:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:598:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:609:8 ctx_call_sc");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:611:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:617:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:628:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:634:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:640:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:643:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:649:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:660:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:666:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:672:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:675:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:677:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:683:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:703:8 CtxImplSC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:705:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:711:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:723:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:734:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:740:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:746:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:757:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:762:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:768:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:779:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:784:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:790:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:796:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}
