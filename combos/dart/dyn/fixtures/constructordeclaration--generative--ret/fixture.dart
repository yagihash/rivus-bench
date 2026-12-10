import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ptflow_generative_arg_field__dynamic_call {
  final int w;

  Ptflow_generative_arg_field__dynamic_call(int v) : w = v {
    p('fixture.dart:14:3 Ptflow_generative_arg_field__dynamic_call');
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:20:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__dynamic_call(a).w;
    return r;
  }
}

Future<void> flow_generative_arg_field__dynamic_call() async {
  p('fixture.dart:29:14 flow_generative_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Ptflow_generative_arg_field__dynamic_fn {
  final int w;

  Ptflow_generative_arg_field__dynamic_fn(int v) : w = v {
    p('fixture.dart:40:3 Ptflow_generative_arg_field__dynamic_fn');
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:45:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__dynamic_fn(a).w;
  return r;
}

Future<void> flow_generative_arg_field__dynamic_fn() async {
  p('fixture.dart:53:14 flow_generative_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Ptflow_generative_arg_field__fn_apply {
  final int w;

  Ptflow_generative_arg_field__fn_apply(int v) : w = v {
    p('fixture.dart:64:3 Ptflow_generative_arg_field__fn_apply');
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:69:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__fn_apply(a).w;
  return r;
}

Future<void> flow_generative_arg_field__fn_apply() async {
  p('fixture.dart:77:14 flow_generative_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Ptctrl_1__dynamic_call {
  final int w;

  Ptctrl_1__dynamic_call(int v) : w = v {
    p('fixture.dart:87:3 Ptctrl_1__dynamic_call');
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:93:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__dynamic_call(a).w;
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

class Ptctrl_1__dynamic_fn {
  final int w;

  Ptctrl_1__dynamic_fn(int v) : w = v {
    p('fixture.dart:113:3 Ptctrl_1__dynamic_fn');
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:118:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__dynamic_fn(a).w;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Ptctrl_1__fn_apply {
  final int w;

  Ptctrl_1__fn_apply(int v) : w = v {
    p('fixture.dart:137:3 Ptctrl_1__fn_apply');
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:142:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__fn_apply(a).w;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:150:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field__dynamic_call': flow_generative_arg_field__dynamic_call, 'flow_generative_arg_field__dynamic_fn': flow_generative_arg_field__dynamic_fn, 'flow_generative_arg_field__fn_apply': flow_generative_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
