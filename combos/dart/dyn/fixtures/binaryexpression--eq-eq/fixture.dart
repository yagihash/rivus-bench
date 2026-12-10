import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int kflow_left__dynamic_call(int v) {
  p('fixture.dart:11:5 kflow_left__dynamic_call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:19:16 CtxDynI.m');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__dynamic_call(l0);
    final rr = kflow_left__dynamic_call(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

Future<void> flow_left__dynamic_call() async {
  p('fixture.dart:31:14 flow_left__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

int kflow_left__dynamic_fn(int v) {
  p('fixture.dart:38:5 kflow_left__dynamic_fn');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:45:14 ctxDynFnI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__dynamic_fn(l0);
  final rr = kflow_left__dynamic_fn(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__dynamic_fn() async {
  p('fixture.dart:56:14 flow_left__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

int kflow_left__fn_apply(int v) {
  p('fixture.dart:63:5 kflow_left__fn_apply');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:70:14 ctxApplyI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__fn_apply(l0);
  final rr = kflow_left__fn_apply(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__fn_apply() async {
  p('fixture.dart:81:14 flow_left__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

int kctrl_1__dynamic_call(int v) {
  p('fixture.dart:87:5 kctrl_1__dynamic_call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:95:16 CtxDynC.m');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__dynamic_call(l0);
    final rr = kctrl_1__dynamic_call(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int kctrl_1__dynamic_fn(int v) {
  p('fixture.dart:114:5 kctrl_1__dynamic_fn');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:121:14 ctxDynFnC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__dynamic_fn(l0);
  final rr = kctrl_1__dynamic_fn(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:132:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int kctrl_1__fn_apply(int v) {
  p('fixture.dart:139:5 kctrl_1__fn_apply');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:146:14 ctxApplyC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__fn_apply(l0);
  final rr = kctrl_1__fn_apply(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:157:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String kflow_left_string__dynamic_call(String v) {
  p('fixture.dart:163:8 kflow_left_string__dynamic_call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

class CtxDynSI {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:171:16 CtxDynSI.m');
    final u = "c30";
    final l0 = ctxSrc;
    final r0 = "c20";
    final l = kflow_left_string__dynamic_call(l0);
    final rr = kflow_left_string__dynamic_call(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

Future<void> flow_left_string__dynamic_call() async {
  p('fixture.dart:183:14 flow_left_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSI();
  await ctxD.m(ctxS);
}

String kflow_left_string__dynamic_fn(String v) {
  p('fixture.dart:190:8 kflow_left_string__dynamic_fn');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxDynFnSI(String ctxSrc) async {
  p('fixture.dart:197:14 ctxDynFnSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__dynamic_fn(l0);
  final rr = kflow_left_string__dynamic_fn(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__dynamic_fn() async {
  p('fixture.dart:208:14 flow_left_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSI;
  await ctxF(ctxS);
}

String kflow_left_string__fn_apply(String v) {
  p('fixture.dart:215:8 kflow_left_string__fn_apply');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxApplySI(String ctxSrc) async {
  p('fixture.dart:222:14 ctxApplySI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__fn_apply(l0);
  final rr = kflow_left_string__fn_apply(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__fn_apply() async {
  p('fixture.dart:233:14 flow_left_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySI, [ctxS]);
}

String kctrl_2__dynamic_call(String v) {
  p('fixture.dart:239:8 kctrl_2__dynamic_call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:247:16 CtxDynSC.m');
    final u = ctxSrc;
    final l0 = "c10";
    final r0 = "c20";
    final l = kctrl_2__dynamic_call(l0);
    final rr = kctrl_2__dynamic_call(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:259:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String kctrl_2__dynamic_fn(String v) {
  p('fixture.dart:266:8 kctrl_2__dynamic_fn');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:273:14 ctxDynFnSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__dynamic_fn(l0);
  final rr = kctrl_2__dynamic_fn(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:284:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String kctrl_2__fn_apply(String v) {
  p('fixture.dart:291:8 kctrl_2__fn_apply');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:298:14 ctxApplySC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__fn_apply(l0);
  final rr = kctrl_2__fn_apply(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:309:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__dynamic_call': flow_left__dynamic_call, 'flow_left__dynamic_fn': flow_left__dynamic_fn, 'flow_left__fn_apply': flow_left__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_left_string__dynamic_call': flow_left_string__dynamic_call, 'flow_left_string__dynamic_fn': flow_left_string__dynamic_fn, 'flow_left_string__fn_apply': flow_left_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
