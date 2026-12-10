import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Wmflow_mixin_super_arg__dynamic_call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__dynamic_call with Wmflow_mixin_super_arg__dynamic_call {}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:21:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> flow_mixin_super_arg__dynamic_call() async {
  p('fixture.dart:31:14 flow_mixin_super_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:40:7 Wmflow_mixin_super_arg__dynamic_fn.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__dynamic_fn with Wmflow_mixin_super_arg__dynamic_fn {}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_super_arg__dynamic_fn() async {
  p('fixture.dart:57:14 flow_mixin_super_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:66:7 Wmflow_mixin_super_arg__fn_apply.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__fn_apply with Wmflow_mixin_super_arg__fn_apply {}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:74:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_super_arg__fn_apply() async {
  p('fixture.dart:83:14 flow_mixin_super_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

mixin Wmctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:91:7 Wmctrl_1__dynamic_call.pass');
    return v;
  }
}

class Whctrl_1__dynamic_call with Wmctrl_1__dynamic_call {}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:100:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:110:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

mixin Wmctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:119:7 Wmctrl_1__dynamic_fn.pass');
    return v;
  }
}

class Whctrl_1__dynamic_fn with Wmctrl_1__dynamic_fn {}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:127:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:136:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

mixin Wmctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:145:7 Wmctrl_1__fn_apply.pass');
    return v;
  }
}

class Whctrl_1__fn_apply with Wmctrl_1__fn_apply {}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:153:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:162:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__dynamic_call': flow_mixin_super_arg__dynamic_call, 'flow_mixin_super_arg__dynamic_fn': flow_mixin_super_arg__dynamic_fn, 'flow_mixin_super_arg__fn_apply': flow_mixin_super_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
