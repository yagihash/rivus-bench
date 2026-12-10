import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Slotflow_body_field_write_read__dynamic_call {
  int s = 0;
  int take() {
    p('fixture.dart:13:7 Slotflow_body_field_write_read__dynamic_call.take');
    return s;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__dynamic_call();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

Future<void> flow_body_field_write_read__dynamic_call() async {
  p('fixture.dart:31:14 flow_body_field_write_read__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Slotflow_body_field_write_read__dynamic_fn {
  int s = 0;
  int take() {
    p('fixture.dart:40:7 Slotflow_body_field_write_read__dynamic_fn.take');
    return s;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:46:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__dynamic_fn();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_body_field_write_read__dynamic_fn() async {
  p('fixture.dart:56:14 flow_body_field_write_read__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Slotflow_body_field_write_read__fn_apply {
  int s = 0;
  int take() {
    p('fixture.dart:65:7 Slotflow_body_field_write_read__fn_apply.take');
    return s;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:71:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__fn_apply();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_body_field_write_read__fn_apply() async {
  p('fixture.dart:81:14 flow_body_field_write_read__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Slotctrl_1__dynamic_call {
  int s = 0;
  int take() {
    p('fixture.dart:89:7 Slotctrl_1__dynamic_call.take');
    return s;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:96:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__dynamic_call();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Slotctrl_1__dynamic_fn {
  int s = 0;
  int take() {
    p('fixture.dart:116:7 Slotctrl_1__dynamic_fn.take');
    return s;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:122:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__dynamic_fn();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:132:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Slotctrl_1__fn_apply {
  int s = 0;
  int take() {
    p('fixture.dart:141:7 Slotctrl_1__fn_apply.take');
    return s;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:147:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__fn_apply();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:157:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Slotflow_body_field_write_read_string__dynamic_call {
  String s = "";
  String take() {
    p('fixture.dart:165:10 Slotflow_body_field_write_read_string__dynamic_call.take');
    return s;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:172:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final o = Slotflow_body_field_write_read_string__dynamic_call();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

Future<void> flow_body_field_write_read_string__dynamic_call() async {
  p('fixture.dart:183:14 flow_body_field_write_read_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Slotflow_body_field_write_read_string__dynamic_fn {
  String s = "";
  String take() {
    p('fixture.dart:192:10 Slotflow_body_field_write_read_string__dynamic_fn.take');
    return s;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:198:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__dynamic_fn();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__dynamic_fn() async {
  p('fixture.dart:208:14 flow_body_field_write_read_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Slotflow_body_field_write_read_string__fn_apply {
  String s = "";
  String take() {
    p('fixture.dart:217:10 Slotflow_body_field_write_read_string__fn_apply.take');
    return s;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:223:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__fn_apply();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__fn_apply() async {
  p('fixture.dart:233:14 flow_body_field_write_read_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Slotctrl_2__dynamic_call {
  String s = "";
  String take() {
    p('fixture.dart:241:10 Slotctrl_2__dynamic_call.take');
    return s;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:248:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final o = Slotctrl_2__dynamic_call();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:259:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Slotctrl_2__dynamic_fn {
  String s = "";
  String take() {
    p('fixture.dart:268:10 Slotctrl_2__dynamic_fn.take');
    return s;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:274:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__dynamic_fn();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:284:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Slotctrl_2__fn_apply {
  String s = "";
  String take() {
    p('fixture.dart:293:10 Slotctrl_2__fn_apply.take');
    return s;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:299:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__fn_apply();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:309:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read__dynamic_call': flow_body_field_write_read__dynamic_call, 'flow_body_field_write_read__dynamic_fn': flow_body_field_write_read__dynamic_fn, 'flow_body_field_write_read__fn_apply': flow_body_field_write_read__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_body_field_write_read_string__dynamic_call': flow_body_field_write_read_string__dynamic_call, 'flow_body_field_write_read_string__dynamic_fn': flow_body_field_write_read_string__dynamic_fn, 'flow_body_field_write_read_string__fn_apply': flow_body_field_write_read_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
