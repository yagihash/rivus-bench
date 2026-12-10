import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fiflow_init_arg_field__dynamic_call {
  final int b;
  Fiflow_init_arg_field__dynamic_call(int v) : this.b = v;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__dynamic_call(a).b;
    sink(r);
  }
}

Future<void> flow_init_arg_field__dynamic_call() async {
  p('fixture.dart:26:14 flow_init_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fiflow_init_arg_field__dynamic_fn {
  final int b;
  Fiflow_init_arg_field__dynamic_fn(int v) : this.b = v;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__dynamic_fn(a).b;
  sink(r);
}

Future<void> flow_init_arg_field__dynamic_fn() async {
  p('fixture.dart:46:14 flow_init_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fiflow_init_arg_field__fn_apply {
  final int b;
  Fiflow_init_arg_field__fn_apply(int v) : this.b = v;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__fn_apply(a).b;
  sink(r);
}

Future<void> flow_init_arg_field__fn_apply() async {
  p('fixture.dart:66:14 flow_init_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Fictrl_1__dynamic_call {
  final int b;
  Fictrl_1__dynamic_call(int v) : this.b = v;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:78:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__dynamic_call(a).b;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:87:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Fictrl_1__dynamic_fn {
  final int b;
  Fictrl_1__dynamic_fn(int v) : this.b = v;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:99:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__dynamic_fn(a).b;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Fictrl_1__fn_apply {
  final int b;
  Fictrl_1__fn_apply(int v) : this.b = v;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:119:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__fn_apply(a).b;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:127:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fiflow_init_arg_field_string__dynamic_call {
  final String b;
  Fiflow_init_arg_field_string__dynamic_call(String v) : this.b = v;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:139:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Fiflow_init_arg_field_string__dynamic_call(a).b;
    sinkString(r);
  }
}

Future<void> flow_init_arg_field_string__dynamic_call() async {
  p('fixture.dart:148:14 flow_init_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fiflow_init_arg_field_string__dynamic_fn {
  final String b;
  Fiflow_init_arg_field_string__dynamic_fn(String v) : this.b = v;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:160:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__dynamic_fn(a).b;
  sinkString(r);
}

Future<void> flow_init_arg_field_string__dynamic_fn() async {
  p('fixture.dart:168:14 flow_init_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fiflow_init_arg_field_string__fn_apply {
  final String b;
  Fiflow_init_arg_field_string__fn_apply(String v) : this.b = v;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:180:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__fn_apply(a).b;
  sinkString(r);
}

Future<void> flow_init_arg_field_string__fn_apply() async {
  p('fixture.dart:188:14 flow_init_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fictrl_2__dynamic_call {
  final String b;
  Fictrl_2__dynamic_call(String v) : this.b = v;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:200:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Fictrl_2__dynamic_call(a).b;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:209:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Fictrl_2__dynamic_fn {
  final String b;
  Fictrl_2__dynamic_fn(String v) : this.b = v;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:221:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__dynamic_fn(a).b;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Fictrl_2__fn_apply {
  final String b;
  Fictrl_2__fn_apply(String v) : this.b = v;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:241:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__fn_apply(a).b;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:249:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field__dynamic_call': flow_init_arg_field__dynamic_call, 'flow_init_arg_field__dynamic_fn': flow_init_arg_field__dynamic_fn, 'flow_init_arg_field__fn_apply': flow_init_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_init_arg_field_string__dynamic_call': flow_init_arg_field_string__dynamic_call, 'flow_init_arg_field_string__dynamic_fn': flow_init_arg_field_string__dynamic_fn, 'flow_init_arg_field_string__fn_apply': flow_init_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
