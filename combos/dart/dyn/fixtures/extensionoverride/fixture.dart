import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Eoflow_extension_override_getter__dynamic_call {
  int v = 0;
}

extension EoExtflow_extension_override_getter__dynamic_call on Eoflow_extension_override_getter__dynamic_call {
  int get peek {
    p('fixture.dart:16:11 EoExtflow_extension_override_getter__dynamic_call.peek');
    return v;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:23:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__dynamic_call();
    b.v = a;
    final r = EoExtflow_extension_override_getter__dynamic_call(b).peek;
    sink(r);
  }
}

Future<void> flow_extension_override_getter__dynamic_call() async {
  p('fixture.dart:34:14 flow_extension_override_getter__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Eoflow_extension_override_getter__dynamic_fn {
  int v = 0;
}

extension EoExtflow_extension_override_getter__dynamic_fn on Eoflow_extension_override_getter__dynamic_fn {
  int get peek {
    p('fixture.dart:46:11 EoExtflow_extension_override_getter__dynamic_fn.peek');
    return v;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:52:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__dynamic_fn();
  b.v = a;
  final r = EoExtflow_extension_override_getter__dynamic_fn(b).peek;
  sink(r);
}

Future<void> flow_extension_override_getter__dynamic_fn() async {
  p('fixture.dart:62:14 flow_extension_override_getter__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Eoflow_extension_override_getter__fn_apply {
  int v = 0;
}

extension EoExtflow_extension_override_getter__fn_apply on Eoflow_extension_override_getter__fn_apply {
  int get peek {
    p('fixture.dart:74:11 EoExtflow_extension_override_getter__fn_apply.peek');
    return v;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:80:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__fn_apply();
  b.v = a;
  final r = EoExtflow_extension_override_getter__fn_apply(b).peek;
  sink(r);
}

Future<void> flow_extension_override_getter__fn_apply() async {
  p('fixture.dart:90:14 flow_extension_override_getter__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Eoctrl_1__dynamic_call {
  int v = 0;
}

extension EoExtctrl_1__dynamic_call on Eoctrl_1__dynamic_call {
  int get peek {
    p('fixture.dart:101:11 EoExtctrl_1__dynamic_call.peek');
    return v;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:108:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__dynamic_call();
    b.v = a;
    final r = EoExtctrl_1__dynamic_call(b).peek;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:119:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Eoctrl_1__dynamic_fn {
  int v = 0;
}

extension EoExtctrl_1__dynamic_fn on Eoctrl_1__dynamic_fn {
  int get peek {
    p('fixture.dart:131:11 EoExtctrl_1__dynamic_fn.peek');
    return v;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:137:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__dynamic_fn();
  b.v = a;
  final r = EoExtctrl_1__dynamic_fn(b).peek;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:147:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Eoctrl_1__fn_apply {
  int v = 0;
}

extension EoExtctrl_1__fn_apply on Eoctrl_1__fn_apply {
  int get peek {
    p('fixture.dart:159:11 EoExtctrl_1__fn_apply.peek');
    return v;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:165:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__fn_apply();
  b.v = a;
  final r = EoExtctrl_1__fn_apply(b).peek;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:175:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Eoflow_extension_override_getter_string__dynamic_call {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__dynamic_call on Eoflow_extension_override_getter_string__dynamic_call {
  String get peek {
    p('fixture.dart:186:14 EoExtflow_extension_override_getter_string__dynamic_call.peek');
    return v;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:193:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final b = Eoflow_extension_override_getter_string__dynamic_call();
    b.v = a;
    final r = EoExtflow_extension_override_getter_string__dynamic_call(b).peek;
    sinkString(r);
  }
}

Future<void> flow_extension_override_getter_string__dynamic_call() async {
  p('fixture.dart:204:14 flow_extension_override_getter_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Eoflow_extension_override_getter_string__dynamic_fn {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__dynamic_fn on Eoflow_extension_override_getter_string__dynamic_fn {
  String get peek {
    p('fixture.dart:216:14 EoExtflow_extension_override_getter_string__dynamic_fn.peek');
    return v;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:222:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__dynamic_fn();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__dynamic_fn(b).peek;
  sinkString(r);
}

Future<void> flow_extension_override_getter_string__dynamic_fn() async {
  p('fixture.dart:232:14 flow_extension_override_getter_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Eoflow_extension_override_getter_string__fn_apply {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__fn_apply on Eoflow_extension_override_getter_string__fn_apply {
  String get peek {
    p('fixture.dart:244:14 EoExtflow_extension_override_getter_string__fn_apply.peek');
    return v;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:250:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__fn_apply();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__fn_apply(b).peek;
  sinkString(r);
}

Future<void> flow_extension_override_getter_string__fn_apply() async {
  p('fixture.dart:260:14 flow_extension_override_getter_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Eoctrl_2__dynamic_call {
  String v = "";
}

extension EoExtctrl_2__dynamic_call on Eoctrl_2__dynamic_call {
  String get peek {
    p('fixture.dart:271:14 EoExtctrl_2__dynamic_call.peek');
    return v;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:278:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final b = Eoctrl_2__dynamic_call();
    b.v = a;
    final r = EoExtctrl_2__dynamic_call(b).peek;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:289:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Eoctrl_2__dynamic_fn {
  String v = "";
}

extension EoExtctrl_2__dynamic_fn on Eoctrl_2__dynamic_fn {
  String get peek {
    p('fixture.dart:301:14 EoExtctrl_2__dynamic_fn.peek');
    return v;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:307:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__dynamic_fn();
  b.v = a;
  final r = EoExtctrl_2__dynamic_fn(b).peek;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:317:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Eoctrl_2__fn_apply {
  String v = "";
}

extension EoExtctrl_2__fn_apply on Eoctrl_2__fn_apply {
  String get peek {
    p('fixture.dart:329:14 EoExtctrl_2__fn_apply.peek');
    return v;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:335:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__fn_apply();
  b.v = a;
  final r = EoExtctrl_2__fn_apply(b).peek;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:345:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__dynamic_call': flow_extension_override_getter__dynamic_call, 'flow_extension_override_getter__dynamic_fn': flow_extension_override_getter__dynamic_fn, 'flow_extension_override_getter__fn_apply': flow_extension_override_getter__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_extension_override_getter_string__dynamic_call': flow_extension_override_getter_string__dynamic_call, 'flow_extension_override_getter_string__dynamic_fn': flow_extension_override_getter_string__dynamic_fn, 'flow_extension_override_getter_string__fn_apply': flow_extension_override_getter_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
