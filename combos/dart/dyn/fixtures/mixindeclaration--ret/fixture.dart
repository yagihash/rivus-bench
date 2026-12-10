import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg__dynamic_call {
  int pass(int x) {
    p('fixture.dart:12:7 Passflow_mixin_method_arg__dynamic_call.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__dynamic_call with Passflow_mixin_method_arg__dynamic_call {}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:20:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> flow_mixin_method_arg__dynamic_call() async {
  p('fixture.dart:30:14 flow_mixin_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:39:7 Passflow_mixin_method_arg__dynamic_fn.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__dynamic_fn with Passflow_mixin_method_arg__dynamic_fn {}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_method_arg__dynamic_fn() async {
  p('fixture.dart:55:14 flow_mixin_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__fn_apply {
  int pass(int x) {
    p('fixture.dart:64:7 Passflow_mixin_method_arg__fn_apply.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__fn_apply with Passflow_mixin_method_arg__fn_apply {}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:71:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_method_arg__fn_apply() async {
  p('fixture.dart:80:14 flow_mixin_method_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

mixin Passctrl_1__dynamic_call {
  int pass(int x) {
    p('fixture.dart:88:7 Passctrl_1__dynamic_call.pass');
    return x;
  }
}
class Hostctrl_1__dynamic_call with Passctrl_1__dynamic_call {}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:96:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:106:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

mixin Passctrl_1__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:115:7 Passctrl_1__dynamic_fn.pass');
    return x;
  }
}
class Hostctrl_1__dynamic_fn with Passctrl_1__dynamic_fn {}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:122:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:131:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

mixin Passctrl_1__fn_apply {
  int pass(int x) {
    p('fixture.dart:140:7 Passctrl_1__fn_apply.pass');
    return x;
  }
}
class Hostctrl_1__fn_apply with Passctrl_1__fn_apply {}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:147:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:156:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__dynamic_call': flow_mixin_method_arg__dynamic_call, 'flow_mixin_method_arg__dynamic_fn': flow_mixin_method_arg__dynamic_fn, 'flow_mixin_method_arg__fn_apply': flow_mixin_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
