import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__dynamic_call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:13:16 Opflow_operator_receiver_field__dynamic_call.+');
    return n + o;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__dynamic_call();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

Future<void> flow_operator_receiver_field__dynamic_call() async {
  p('fixture.dart:32:14 flow_operator_receiver_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Opflow_operator_receiver_field__dynamic_fn {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:41:16 Opflow_operator_receiver_field__dynamic_fn.+');
    return n + o;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__dynamic_fn();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__dynamic_fn() async {
  p('fixture.dart:58:14 flow_operator_receiver_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Opflow_operator_receiver_field__fn_apply {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:67:16 Opflow_operator_receiver_field__fn_apply.+');
    return n + o;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__fn_apply();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__fn_apply() async {
  p('fixture.dart:84:14 flow_operator_receiver_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Opctrl_1__dynamic_call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:92:16 Opctrl_1__dynamic_call.+');
    return n + o;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:99:16 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__dynamic_call();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Opctrl_1__dynamic_fn {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:120:16 Opctrl_1__dynamic_fn.+');
    return n + o;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:126:14 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__dynamic_fn();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:137:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Opctrl_1__fn_apply {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:146:16 Opctrl_1__fn_apply.+');
    return n + o;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:152:14 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__fn_apply();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:163:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Opflow_operator_receiver_field_string__dynamic_call {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:171:19 Opflow_operator_receiver_field_string__dynamic_call.+');
    return n + o;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:178:16 CtxDynSE.m');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final o = Opflow_operator_receiver_field_string__dynamic_call();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

Future<void> flow_operator_receiver_field_string__dynamic_call() async {
  p('fixture.dart:190:14 flow_operator_receiver_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Opflow_operator_receiver_field_string__dynamic_fn {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:199:19 Opflow_operator_receiver_field_string__dynamic_fn.+');
    return n + o;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:205:14 ctxDynFnSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__dynamic_fn();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__dynamic_fn() async {
  p('fixture.dart:216:14 flow_operator_receiver_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Opflow_operator_receiver_field_string__fn_apply {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:225:19 Opflow_operator_receiver_field_string__fn_apply.+');
    return n + o;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:231:14 ctxApplySE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__fn_apply();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__fn_apply() async {
  p('fixture.dart:242:14 flow_operator_receiver_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Opctrl_2__dynamic_call {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:250:19 Opctrl_2__dynamic_call.+');
    return n + o;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:257:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final o = Opctrl_2__dynamic_call();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:269:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Opctrl_2__dynamic_fn {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:278:19 Opctrl_2__dynamic_fn.+');
    return n + o;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:284:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__dynamic_fn();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:295:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Opctrl_2__fn_apply {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:304:19 Opctrl_2__fn_apply.+');
    return n + o;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__fn_apply();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:321:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__dynamic_call': flow_operator_receiver_field__dynamic_call, 'flow_operator_receiver_field__dynamic_fn': flow_operator_receiver_field__dynamic_fn, 'flow_operator_receiver_field__fn_apply': flow_operator_receiver_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_operator_receiver_field_string__dynamic_call': flow_operator_receiver_field_string__dynamic_call, 'flow_operator_receiver_field_string__dynamic_fn': flow_operator_receiver_field_string__dynamic_fn, 'flow_operator_receiver_field_string__fn_apply': flow_operator_receiver_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
