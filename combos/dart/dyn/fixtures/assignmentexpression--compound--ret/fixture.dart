import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cpflow_operator_arg__dynamic_call {
  int v = 0;
  Cpflow_operator_arg__dynamic_call operator +(int by) {
    p('fixture.dart:13:46 Cpflow_operator_arg__dynamic_call.+');
    return Cpflow_operator_arg__dynamic_call()..v = v + by;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:20:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__dynamic_call();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  }
}

Future<void> flow_operator_arg__dynamic_call() async {
  p('fixture.dart:32:14 flow_operator_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Cpflow_operator_arg__dynamic_fn {
  int v = 0;
  Cpflow_operator_arg__dynamic_fn operator +(int by) {
    p('fixture.dart:42:44 Cpflow_operator_arg__dynamic_fn.+');
    return Cpflow_operator_arg__dynamic_fn()..v = v + by;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__dynamic_fn();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> flow_operator_arg__dynamic_fn() async {
  p('fixture.dart:59:14 flow_operator_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Cpflow_operator_arg__fn_apply {
  int v = 0;
  Cpflow_operator_arg__fn_apply operator +(int by) {
    p('fixture.dart:69:42 Cpflow_operator_arg__fn_apply.+');
    return Cpflow_operator_arg__fn_apply()..v = v + by;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxApplyE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__fn_apply();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> flow_operator_arg__fn_apply() async {
  p('fixture.dart:86:14 flow_operator_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Cpctrl_1__dynamic_call {
  int v = 0;
  Cpctrl_1__dynamic_call operator +(int by) {
    p('fixture.dart:95:35 Cpctrl_1__dynamic_call.+');
    return Cpctrl_1__dynamic_call()..v = v + by;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:102:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__dynamic_call();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:114:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Cpctrl_1__dynamic_fn {
  int v = 0;
  Cpctrl_1__dynamic_fn operator +(int by) {
    p('fixture.dart:124:33 Cpctrl_1__dynamic_fn.+');
    return Cpctrl_1__dynamic_fn()..v = v + by;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:130:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__dynamic_fn();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Cpctrl_1__fn_apply {
  int v = 0;
  Cpctrl_1__fn_apply operator +(int by) {
    p('fixture.dart:151:31 Cpctrl_1__fn_apply.+');
    return Cpctrl_1__fn_apply()..v = v + by;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:157:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__fn_apply();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:168:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg__dynamic_call': flow_operator_arg__dynamic_call, 'flow_operator_arg__dynamic_fn': flow_operator_arg__dynamic_fn, 'flow_operator_arg__fn_apply': flow_operator_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
