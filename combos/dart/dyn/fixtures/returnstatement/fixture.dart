import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__dynamic_call(int v, int w, int c) {
  p('fixture.dart:11:5 fflow_return_early__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__dynamic_call(a, b, c);
    sink(r);
  }
}

Future<void> flow_return_early__dynamic_call() async {
  p('fixture.dart:31:14 flow_return_early__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int fflow_return_early__dynamic_fn(int v, int w, int c) {
  p('fixture.dart:38:5 fflow_return_early__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:46:14 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__dynamic_fn(a, b, c);
  sink(r);
}

Future<void> flow_return_early__dynamic_fn() async {
  p('fixture.dart:56:14 flow_return_early__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int fflow_return_early__fn_apply(int v, int w, int c) {
  p('fixture.dart:63:5 fflow_return_early__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:71:14 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__fn_apply(a, b, c);
  sink(r);
}

Future<void> flow_return_early__fn_apply() async {
  p('fixture.dart:81:14 flow_return_early__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int fflow_return_cond__dynamic_call(int v, int w, int c) {
  p('fixture.dart:87:5 fflow_return_cond__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:96:16 CtxDynI.m');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__dynamic_call(a, b, c);
    sink(r);
  }
}

Future<void> flow_return_cond__dynamic_call() async {
  p('fixture.dart:107:14 flow_return_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

int fflow_return_cond__dynamic_fn(int v, int w, int c) {
  p('fixture.dart:114:5 fflow_return_cond__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:122:14 ctxDynFnI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__dynamic_fn(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__dynamic_fn() async {
  p('fixture.dart:132:14 flow_return_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

int fflow_return_cond__fn_apply(int v, int w, int c) {
  p('fixture.dart:139:5 fflow_return_cond__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:147:14 ctxApplyI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__fn_apply(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__fn_apply() async {
  p('fixture.dart:157:14 flow_return_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

int fctrl_1__dynamic_call(int v, int w, int c) {
  p('fixture.dart:163:5 fctrl_1__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:172:16 CtxDynC.m');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__dynamic_call(a, b, c);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:183:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int fctrl_1__dynamic_fn(int v, int w, int c) {
  p('fixture.dart:190:5 fctrl_1__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxDynFnC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__dynamic_fn(a, b, c);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:208:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int fctrl_1__fn_apply(int v, int w, int c) {
  p('fixture.dart:215:5 fctrl_1__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:223:14 ctxApplyC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__fn_apply(a, b, c);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:233:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String fflow_return_early_string__dynamic_call(String v, String w, int c) {
  p('fixture.dart:239:8 fflow_return_early_string__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:248:16 CtxDynSE.m');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    final r = fflow_return_early_string__dynamic_call(a, b, c);
    sinkString(r);
  }
}

Future<void> flow_return_early_string__dynamic_call() async {
  p('fixture.dart:259:14 flow_return_early_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String fflow_return_early_string__dynamic_fn(String v, String w, int c) {
  p('fixture.dart:266:8 fflow_return_early_string__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:274:14 ctxDynFnSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__dynamic_fn(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__dynamic_fn() async {
  p('fixture.dart:284:14 flow_return_early_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String fflow_return_early_string__fn_apply(String v, String w, int c) {
  p('fixture.dart:291:8 fflow_return_early_string__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:299:14 ctxApplySE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__fn_apply(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__fn_apply() async {
  p('fixture.dart:309:14 flow_return_early_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String fctrl_2__dynamic_call(String v, String w, int c) {
  p('fixture.dart:315:8 fctrl_2__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:324:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_2__dynamic_call(a, b, c);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:335:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String fctrl_2__dynamic_fn(String v, String w, int c) {
  p('fixture.dart:342:8 fctrl_2__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:350:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__dynamic_fn(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:360:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String fctrl_2__fn_apply(String v, String w, int c) {
  p('fixture.dart:367:8 fctrl_2__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:375:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__fn_apply(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:385:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__dynamic_call': flow_return_early__dynamic_call, 'flow_return_early__dynamic_fn': flow_return_early__dynamic_fn, 'flow_return_early__fn_apply': flow_return_early__fn_apply, 'flow_return_cond__dynamic_call': flow_return_cond__dynamic_call, 'flow_return_cond__dynamic_fn': flow_return_cond__dynamic_fn, 'flow_return_cond__fn_apply': flow_return_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_return_early_string__dynamic_call': flow_return_early_string__dynamic_call, 'flow_return_early_string__dynamic_fn': flow_return_early_string__dynamic_fn, 'flow_return_early_string__fn_apply': flow_return_early_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
