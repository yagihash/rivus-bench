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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__dynamic_call(a).w;
    sink(r);
  }
}

Future<void> flow_generative_arg_field__dynamic_call() async {
  p('fixture.dart:29:14 flow_generative_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Ptflow_generative_arg_field__dynamic_fn {
  final int w;

  Ptflow_generative_arg_field__dynamic_fn(int v) : w = v {
    p('fixture.dart:39:3 Ptflow_generative_arg_field__dynamic_fn');
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__dynamic_fn(a).w;
  sink(r);
}

Future<void> flow_generative_arg_field__dynamic_fn() async {
  p('fixture.dart:52:14 flow_generative_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Ptflow_generative_arg_field__fn_apply {
  final int w;

  Ptflow_generative_arg_field__fn_apply(int v) : w = v {
    p('fixture.dart:62:3 Ptflow_generative_arg_field__fn_apply');
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__fn_apply(a).w;
  sink(r);
}

Future<void> flow_generative_arg_field__fn_apply() async {
  p('fixture.dart:75:14 flow_generative_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Ptctrl_1__dynamic_call {
  final int w;

  Ptctrl_1__dynamic_call(int v) : w = v {
    p('fixture.dart:84:3 Ptctrl_1__dynamic_call');
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:90:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__dynamic_call(a).w;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Ptctrl_1__dynamic_fn {
  final int w;

  Ptctrl_1__dynamic_fn(int v) : w = v {
    p('fixture.dart:109:3 Ptctrl_1__dynamic_fn');
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:114:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__dynamic_fn(a).w;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Ptctrl_1__fn_apply {
  final int w;

  Ptctrl_1__fn_apply(int v) : w = v {
    p('fixture.dart:132:3 Ptctrl_1__fn_apply');
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:137:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__fn_apply(a).w;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Ptflow_generative_arg_field_string__dynamic_call {
  final String w;

  Ptflow_generative_arg_field_string__dynamic_call(String v) : w = v {
    p('fixture.dart:154:3 Ptflow_generative_arg_field_string__dynamic_call');
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:160:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Ptflow_generative_arg_field_string__dynamic_call(a).w;
    sinkString(r);
  }
}

Future<void> flow_generative_arg_field_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_generative_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Ptflow_generative_arg_field_string__dynamic_fn {
  final String w;

  Ptflow_generative_arg_field_string__dynamic_fn(String v) : w = v {
    p('fixture.dart:179:3 Ptflow_generative_arg_field_string__dynamic_fn');
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:184:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ptflow_generative_arg_field_string__dynamic_fn(a).w;
  sinkString(r);
}

Future<void> flow_generative_arg_field_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_generative_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Ptflow_generative_arg_field_string__fn_apply {
  final String w;

  Ptflow_generative_arg_field_string__fn_apply(String v) : w = v {
    p('fixture.dart:202:3 Ptflow_generative_arg_field_string__fn_apply');
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:207:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ptflow_generative_arg_field_string__fn_apply(a).w;
  sinkString(r);
}

Future<void> flow_generative_arg_field_string__fn_apply() async {
  p('fixture.dart:215:14 flow_generative_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Ptctrl_2__dynamic_call {
  final String w;

  Ptctrl_2__dynamic_call(String v) : w = v {
    p('fixture.dart:224:3 Ptctrl_2__dynamic_call');
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:230:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Ptctrl_2__dynamic_call(a).w;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Ptctrl_2__dynamic_fn {
  final String w;

  Ptctrl_2__dynamic_fn(String v) : w = v {
    p('fixture.dart:249:3 Ptctrl_2__dynamic_fn');
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:254:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ptctrl_2__dynamic_fn(a).w;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Ptctrl_2__fn_apply {
  final String w;

  Ptctrl_2__fn_apply(String v) : w = v {
    p('fixture.dart:272:3 Ptctrl_2__fn_apply');
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:277:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ptctrl_2__fn_apply(a).w;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field__dynamic_call': flow_generative_arg_field__dynamic_call, 'flow_generative_arg_field__dynamic_fn': flow_generative_arg_field__dynamic_fn, 'flow_generative_arg_field__fn_apply': flow_generative_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_generative_arg_field_string__dynamic_call': flow_generative_arg_field_string__dynamic_call, 'flow_generative_arg_field_string__dynamic_fn': flow_generative_arg_field_string__dynamic_fn, 'flow_generative_arg_field_string__fn_apply': flow_generative_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
