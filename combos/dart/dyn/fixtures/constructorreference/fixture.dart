import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field__dynamic_call {
  final int n;
  Bxflow_tearoff_arg_field__dynamic_call.named(this.n);
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__dynamic_call.named;
    final r = f(a).n;
    sink(r);
  }
}

Future<void> flow_tearoff_arg_field__dynamic_call() async {
  p('fixture.dart:27:14 flow_tearoff_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Bxflow_tearoff_arg_field__dynamic_fn {
  final int n;
  Bxflow_tearoff_arg_field__dynamic_fn.named(this.n);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__dynamic_fn.named;
  final r = f(a).n;
  sink(r);
}

Future<void> flow_tearoff_arg_field__dynamic_fn() async {
  p('fixture.dart:48:14 flow_tearoff_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Bxflow_tearoff_arg_field__fn_apply {
  final int n;
  Bxflow_tearoff_arg_field__fn_apply.named(this.n);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:60:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__fn_apply.named;
  final r = f(a).n;
  sink(r);
}

Future<void> flow_tearoff_arg_field__fn_apply() async {
  p('fixture.dart:69:14 flow_tearoff_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Bxctrl_1__dynamic_call {
  final int n;
  Bxctrl_1__dynamic_call.named(this.n);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:81:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__dynamic_call.named;
    final r = f(a).n;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:91:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Bxctrl_1__dynamic_fn {
  final int n;
  Bxctrl_1__dynamic_fn.named(this.n);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:103:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__dynamic_fn.named;
  final r = f(a).n;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:112:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Bxctrl_1__fn_apply {
  final int n;
  Bxctrl_1__fn_apply.named(this.n);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__fn_apply.named;
  final r = f(a).n;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:133:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Bxflow_tearoff_arg_field_string__dynamic_call {
  final String n;
  Bxflow_tearoff_arg_field_string__dynamic_call.named(this.n);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:145:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final f = Bxflow_tearoff_arg_field_string__dynamic_call.named;
    final r = f(a).n;
    sinkString(r);
  }
}

Future<void> flow_tearoff_arg_field_string__dynamic_call() async {
  p('fixture.dart:155:14 flow_tearoff_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Bxflow_tearoff_arg_field_string__dynamic_fn {
  final String n;
  Bxflow_tearoff_arg_field_string__dynamic_fn.named(this.n);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:167:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__dynamic_fn.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> flow_tearoff_arg_field_string__dynamic_fn() async {
  p('fixture.dart:176:14 flow_tearoff_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Bxflow_tearoff_arg_field_string__fn_apply {
  final String n;
  Bxflow_tearoff_arg_field_string__fn_apply.named(this.n);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:188:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__fn_apply.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> flow_tearoff_arg_field_string__fn_apply() async {
  p('fixture.dart:197:14 flow_tearoff_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Bxctrl_2__dynamic_call {
  final String n;
  Bxctrl_2__dynamic_call.named(this.n);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:209:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final f = Bxctrl_2__dynamic_call.named;
    final r = f(a).n;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:219:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Bxctrl_2__dynamic_fn {
  final String n;
  Bxctrl_2__dynamic_fn.named(this.n);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:231:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__dynamic_fn.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:240:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Bxctrl_2__fn_apply {
  final String n;
  Bxctrl_2__fn_apply.named(this.n);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:252:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__fn_apply.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:261:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field__dynamic_call': flow_tearoff_arg_field__dynamic_call, 'flow_tearoff_arg_field__dynamic_fn': flow_tearoff_arg_field__dynamic_fn, 'flow_tearoff_arg_field__fn_apply': flow_tearoff_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_tearoff_arg_field_string__dynamic_call': flow_tearoff_arg_field_string__dynamic_call, 'flow_tearoff_arg_field_string__dynamic_fn': flow_tearoff_arg_field_string__dynamic_fn, 'flow_tearoff_arg_field_string__fn_apply': flow_tearoff_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
