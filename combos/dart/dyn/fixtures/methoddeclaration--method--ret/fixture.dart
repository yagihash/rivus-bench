import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Mtflow_method_arg_result__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Mtflow_method_arg_result__dynamic_call.pass');
    return v;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:19:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__dynamic_call();
    final r = o.pass(a);
    return r;
  }
}

Future<void> flow_method_arg_result__dynamic_call() async {
  p('fixture.dart:29:14 flow_method_arg_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Mtflow_method_arg_result__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:38:7 Mtflow_method_arg_result__dynamic_fn.pass');
    return v;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:44:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__dynamic_fn();
  final r = o.pass(a);
  return r;
}

Future<void> flow_method_arg_result__dynamic_fn() async {
  p('fixture.dart:53:14 flow_method_arg_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Mtflow_method_arg_result__fn_apply {
  int pass(int v) {
    p('fixture.dart:62:7 Mtflow_method_arg_result__fn_apply.pass');
    return v;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:68:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__fn_apply();
  final r = o.pass(a);
  return r;
}

Future<void> flow_method_arg_result__fn_apply() async {
  p('fixture.dart:77:14 flow_method_arg_result__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Mtctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:85:7 Mtctrl_1__dynamic_call.pass');
    return v;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:92:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Mtctrl_1__dynamic_call();
    final r = o.pass(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:102:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Mtctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:111:7 Mtctrl_1__dynamic_fn.pass');
    return v;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:117:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__dynamic_fn();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Mtctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:135:7 Mtctrl_1__fn_apply.pass');
    return v;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:141:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__fn_apply();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:150:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result__dynamic_call': flow_method_arg_result__dynamic_call, 'flow_method_arg_result__dynamic_fn': flow_method_arg_result__dynamic_fn, 'flow_method_arg_result__fn_apply': flow_method_arg_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
