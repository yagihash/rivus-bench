import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cpflow_operator_arg__dynamic_call {
  int v = 0;
  Cpflow_operator_arg__dynamic_call operator +(int by) {
    p('fixture.dart:13:46 Cpflow_operator_arg__dynamic_call.+');
    return Cpflow_operator_arg__dynamic_call()..v = v + by;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__dynamic_call();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  }
}

Future<void> flow_operator_arg__dynamic_call() async {
  p('fixture.dart:32:14 flow_operator_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Cpflow_operator_arg__dynamic_fn {
  int v = 0;
  Cpflow_operator_arg__dynamic_fn operator +(int by) {
    p('fixture.dart:41:44 Cpflow_operator_arg__dynamic_fn.+');
    return Cpflow_operator_arg__dynamic_fn()..v = v + by;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__dynamic_fn();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> flow_operator_arg__dynamic_fn() async {
  p('fixture.dart:58:14 flow_operator_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Cpflow_operator_arg__fn_apply {
  int v = 0;
  Cpflow_operator_arg__fn_apply operator +(int by) {
    p('fixture.dart:67:42 Cpflow_operator_arg__fn_apply.+');
    return Cpflow_operator_arg__fn_apply()..v = v + by;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxApplyE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__fn_apply();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> flow_operator_arg__fn_apply() async {
  p('fixture.dart:84:14 flow_operator_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Cpctrl_1__dynamic_call {
  int v = 0;
  Cpctrl_1__dynamic_call operator +(int by) {
    p('fixture.dart:92:35 Cpctrl_1__dynamic_call.+');
    return Cpctrl_1__dynamic_call()..v = v + by;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:99:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__dynamic_call();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Cpctrl_1__dynamic_fn {
  int v = 0;
  Cpctrl_1__dynamic_fn operator +(int by) {
    p('fixture.dart:120:33 Cpctrl_1__dynamic_fn.+');
    return Cpctrl_1__dynamic_fn()..v = v + by;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:126:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__dynamic_fn();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:137:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Cpctrl_1__fn_apply {
  int v = 0;
  Cpctrl_1__fn_apply operator +(int by) {
    p('fixture.dart:146:31 Cpctrl_1__fn_apply.+');
    return Cpctrl_1__fn_apply()..v = v + by;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:152:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__fn_apply();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:163:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Cpflow_operator_arg_string__dynamic_call {
  String v = "";
  Cpflow_operator_arg_string__dynamic_call operator +(String by) {
    p('fixture.dart:171:53 Cpflow_operator_arg_string__dynamic_call.+');
    return Cpflow_operator_arg_string__dynamic_call()..v = v + by;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:178:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c30";
    var b = Cpflow_operator_arg_string__dynamic_call();
    b.v = "c20";
    b += a;
    final r = b.v;
    sinkString(r);
  }
}

Future<void> flow_operator_arg_string__dynamic_call() async {
  p('fixture.dart:190:14 flow_operator_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Cpflow_operator_arg_string__dynamic_fn {
  String v = "";
  Cpflow_operator_arg_string__dynamic_fn operator +(String by) {
    p('fixture.dart:199:51 Cpflow_operator_arg_string__dynamic_fn.+');
    return Cpflow_operator_arg_string__dynamic_fn()..v = v + by;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:205:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__dynamic_fn();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_operator_arg_string__dynamic_fn() async {
  p('fixture.dart:216:14 flow_operator_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Cpflow_operator_arg_string__fn_apply {
  String v = "";
  Cpflow_operator_arg_string__fn_apply operator +(String by) {
    p('fixture.dart:225:49 Cpflow_operator_arg_string__fn_apply.+');
    return Cpflow_operator_arg_string__fn_apply()..v = v + by;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:231:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__fn_apply();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_operator_arg_string__fn_apply() async {
  p('fixture.dart:242:14 flow_operator_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Cpctrl_2__dynamic_call {
  String v = "";
  Cpctrl_2__dynamic_call operator +(String by) {
    p('fixture.dart:250:35 Cpctrl_2__dynamic_call.+');
    return Cpctrl_2__dynamic_call()..v = v + by;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:257:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    var b = Cpctrl_2__dynamic_call();
    b.v = "c20";
    b += a;
    final r = b.v;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:269:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Cpctrl_2__dynamic_fn {
  String v = "";
  Cpctrl_2__dynamic_fn operator +(String by) {
    p('fixture.dart:278:33 Cpctrl_2__dynamic_fn.+');
    return Cpctrl_2__dynamic_fn()..v = v + by;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:284:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__dynamic_fn();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:295:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Cpctrl_2__fn_apply {
  String v = "";
  Cpctrl_2__fn_apply operator +(String by) {
    p('fixture.dart:304:31 Cpctrl_2__fn_apply.+');
    return Cpctrl_2__fn_apply()..v = v + by;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__fn_apply();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:321:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg__dynamic_call': flow_operator_arg__dynamic_call, 'flow_operator_arg__dynamic_fn': flow_operator_arg__dynamic_fn, 'flow_operator_arg__fn_apply': flow_operator_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_operator_arg_string__dynamic_call': flow_operator_arg_string__dynamic_call, 'flow_operator_arg_string__dynamic_fn': flow_operator_arg_string__dynamic_fn, 'flow_operator_arg_string__fn_apply': flow_operator_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
