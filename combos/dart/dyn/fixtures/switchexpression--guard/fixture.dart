import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynE.m');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

Future<void> flow_guard_a__dynamic_call() async {
  p('fixture.dart:26:14 flow_guard_a__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:33:14 ctxDynFnE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_a__dynamic_fn() async {
  p('fixture.dart:46:14 flow_guard_a__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:53:14 ctxApplyE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_a__fn_apply() async {
  p('fixture.dart:66:14 flow_guard_a__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:73:16 CtxDynI.m');
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

Future<void> flow_guard_scrutinee__dynamic_call() async {
  p('fixture.dart:87:14 flow_guard_scrutinee__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:94:14 ctxDynFnI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_scrutinee__dynamic_fn() async {
  p('fixture.dart:107:14 flow_guard_scrutinee__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:114:14 ctxApplyI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_scrutinee__fn_apply() async {
  p('fixture.dart:127:14 flow_guard_scrutinee__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:134:16 CtxDynC.m');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:148:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxDynFnC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:168:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:175:14 ctxApplyC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:188:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:195:16 CtxDynSE.m');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

Future<void> flow_guard_a_string__dynamic_call() async {
  p('fixture.dart:209:14 flow_guard_a_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:216:14 ctxDynFnSE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> flow_guard_a_string__dynamic_fn() async {
  p('fixture.dart:229:14 flow_guard_a_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:236:14 ctxApplySE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> flow_guard_a_string__fn_apply() async {
  p('fixture.dart:249:14 flow_guard_a_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:256:16 CtxDynSC.m');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => "c10",
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:270:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:277:14 ctxDynFnSC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:290:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:297:14 ctxApplySC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:310:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_a__dynamic_call': flow_guard_a__dynamic_call, 'flow_guard_a__dynamic_fn': flow_guard_a__dynamic_fn, 'flow_guard_a__fn_apply': flow_guard_a__fn_apply, 'flow_guard_scrutinee__dynamic_call': flow_guard_scrutinee__dynamic_call, 'flow_guard_scrutinee__dynamic_fn': flow_guard_scrutinee__dynamic_fn, 'flow_guard_scrutinee__fn_apply': flow_guard_scrutinee__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_guard_a_string__dynamic_call': flow_guard_a_string__dynamic_call, 'flow_guard_a_string__dynamic_fn': flow_guard_a_string__dynamic_fn, 'flow_guard_a_string__fn_apply': flow_guard_a_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
