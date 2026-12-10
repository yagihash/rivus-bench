import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field__dynamic_call(final int x, var int y) {
  this {
    p('fixture.dart:12:3 Pdflow_primary_arg_field__dynamic_call');
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:18:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__dynamic_call(a, -5).x;
    sink(r);
  }
}

Future<void> flow_primary_arg_field__dynamic_call() async {
  p('fixture.dart:27:14 flow_primary_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Pdflow_primary_arg_field__dynamic_fn(final int x, var int y) {
  this {
    p('fixture.dart:35:3 Pdflow_primary_arg_field__dynamic_fn');
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__dynamic_fn(a, -5).x;
  sink(r);
}

Future<void> flow_primary_arg_field__dynamic_fn() async {
  p('fixture.dart:48:14 flow_primary_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Pdflow_primary_arg_field__fn_apply(final int x, var int y) {
  this {
    p('fixture.dart:56:3 Pdflow_primary_arg_field__fn_apply');
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__fn_apply(a, -5).x;
  sink(r);
}

Future<void> flow_primary_arg_field__fn_apply() async {
  p('fixture.dart:69:14 flow_primary_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Pdctrl_1__dynamic_call(final int x, var int y) {
  this {
    p('fixture.dart:76:3 Pdctrl_1__dynamic_call');
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:82:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__dynamic_call(a, -5).x;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:91:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Pdctrl_1__dynamic_fn(final int x, var int y) {
  this {
    p('fixture.dart:99:3 Pdctrl_1__dynamic_fn');
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:104:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__dynamic_fn(a, -5).x;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:112:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Pdctrl_1__fn_apply(final int x, var int y) {
  this {
    p('fixture.dart:120:3 Pdctrl_1__fn_apply');
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:125:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__fn_apply(a, -5).x;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:133:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Pdflow_primary_arg_field_string__dynamic_call(final String x, var String y) {
  this {
    p('fixture.dart:140:3 Pdflow_primary_arg_field_string__dynamic_call');
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:146:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Pdflow_primary_arg_field_string__dynamic_call(a, "mark").x;
    sinkString(r);
  }
}

Future<void> flow_primary_arg_field_string__dynamic_call() async {
  p('fixture.dart:155:14 flow_primary_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Pdflow_primary_arg_field_string__dynamic_fn(final String x, var String y) {
  this {
    p('fixture.dart:163:3 Pdflow_primary_arg_field_string__dynamic_fn');
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:168:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__dynamic_fn(a, "mark").x;
  sinkString(r);
}

Future<void> flow_primary_arg_field_string__dynamic_fn() async {
  p('fixture.dart:176:14 flow_primary_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Pdflow_primary_arg_field_string__fn_apply(final String x, var String y) {
  this {
    p('fixture.dart:184:3 Pdflow_primary_arg_field_string__fn_apply');
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:189:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__fn_apply(a, "mark").x;
  sinkString(r);
}

Future<void> flow_primary_arg_field_string__fn_apply() async {
  p('fixture.dart:197:14 flow_primary_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Pdctrl_2__dynamic_call(final String x, var String y) {
  this {
    p('fixture.dart:204:3 Pdctrl_2__dynamic_call');
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:210:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Pdctrl_2__dynamic_call(a, "mark").x;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:219:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Pdctrl_2__dynamic_fn(final String x, var String y) {
  this {
    p('fixture.dart:227:3 Pdctrl_2__dynamic_fn');
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:232:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__dynamic_fn(a, "mark").x;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:240:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Pdctrl_2__fn_apply(final String x, var String y) {
  this {
    p('fixture.dart:248:3 Pdctrl_2__fn_apply');
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:253:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__fn_apply(a, "mark").x;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:261:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field__dynamic_call': flow_primary_arg_field__dynamic_call, 'flow_primary_arg_field__dynamic_fn': flow_primary_arg_field__dynamic_fn, 'flow_primary_arg_field__fn_apply': flow_primary_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_primary_arg_field_string__dynamic_call': flow_primary_arg_field_string__dynamic_call, 'flow_primary_arg_field_string__dynamic_fn': flow_primary_arg_field_string__dynamic_fn, 'flow_primary_arg_field_string__fn_apply': flow_primary_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
