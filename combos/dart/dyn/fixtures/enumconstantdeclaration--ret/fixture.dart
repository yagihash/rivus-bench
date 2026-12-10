import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Lvflow_enum_method_arg__dynamic_call {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__dynamic_call(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:19:7 Lvflow_enum_method_arg__dynamic_call.bump');
    return rank + by;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:26:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final l = Lvflow_enum_method_arg__dynamic_call.low;
    final r = l.bump(a);
    return r;
  }
}

Future<void> flow_enum_method_arg__dynamic_call() async {
  p('fixture.dart:36:14 flow_enum_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

enum Lvflow_enum_method_arg__dynamic_fn {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__dynamic_fn(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:52:7 Lvflow_enum_method_arg__dynamic_fn.bump');
    return rank + by;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:58:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__dynamic_fn.low;
  final r = l.bump(a);
  return r;
}

Future<void> flow_enum_method_arg__dynamic_fn() async {
  p('fixture.dart:67:14 flow_enum_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

enum Lvflow_enum_method_arg__fn_apply {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__fn_apply(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:83:7 Lvflow_enum_method_arg__fn_apply.bump');
    return rank + by;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:89:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__fn_apply.low;
  final r = l.bump(a);
  return r;
}

Future<void> flow_enum_method_arg__fn_apply() async {
  p('fixture.dart:98:14 flow_enum_method_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

enum Lvctrl_1__dynamic_call {
  low(0),
  high(-5);

  const Lvctrl_1__dynamic_call(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:113:7 Lvctrl_1__dynamic_call.bump');
    return rank + by;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:120:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final l = Lvctrl_1__dynamic_call.low;
    final r = l.bump(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:130:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

enum Lvctrl_1__dynamic_fn {
  low(0),
  high(-5);

  const Lvctrl_1__dynamic_fn(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:146:7 Lvctrl_1__dynamic_fn.bump');
    return rank + by;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:152:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__dynamic_fn.low;
  final r = l.bump(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:161:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

enum Lvctrl_1__fn_apply {
  low(0),
  high(-5);

  const Lvctrl_1__fn_apply(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:177:7 Lvctrl_1__fn_apply.bump');
    return rank + by;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:183:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__fn_apply.low;
  final r = l.bump(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:192:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg__dynamic_call': flow_enum_method_arg__dynamic_call, 'flow_enum_method_arg__dynamic_fn': flow_enum_method_arg__dynamic_fn, 'flow_enum_method_arg__fn_apply': flow_enum_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
