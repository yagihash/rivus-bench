import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Heldflow_class_method_arg__dynamic_call {
  int give(int v) {
    p('fixture.dart:12:7 Heldflow_class_method_arg__dynamic_call.give');
    return v;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:19:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__dynamic_call();
    final r = h.give(a);
    sink(r);
  }
}

Future<void> flow_class_method_arg__dynamic_call() async {
  p('fixture.dart:29:14 flow_class_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Heldflow_class_method_arg__dynamic_fn {
  int give(int v) {
    p('fixture.dart:37:7 Heldflow_class_method_arg__dynamic_fn.give');
    return v;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__dynamic_fn();
  final r = h.give(a);
  sink(r);
}

Future<void> flow_class_method_arg__dynamic_fn() async {
  p('fixture.dart:52:14 flow_class_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Heldflow_class_method_arg__fn_apply {
  int give(int v) {
    p('fixture.dart:60:7 Heldflow_class_method_arg__fn_apply.give');
    return v;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:66:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__fn_apply();
  final r = h.give(a);
  sink(r);
}

Future<void> flow_class_method_arg__fn_apply() async {
  p('fixture.dart:75:14 flow_class_method_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Heldctrl_1__dynamic_call {
  int give(int v) {
    p('fixture.dart:82:7 Heldctrl_1__dynamic_call.give');
    return v;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:89:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__dynamic_call();
    final r = h.give(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Heldctrl_1__dynamic_fn {
  int give(int v) {
    p('fixture.dart:107:7 Heldctrl_1__dynamic_fn.give');
    return v;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:113:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__dynamic_fn();
  final r = h.give(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Heldctrl_1__fn_apply {
  int give(int v) {
    p('fixture.dart:130:7 Heldctrl_1__fn_apply.give');
    return v;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:136:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__fn_apply();
  final r = h.give(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Heldflow_class_method_arg_string__dynamic_call {
  String give(String v) {
    p('fixture.dart:152:10 Heldflow_class_method_arg_string__dynamic_call.give');
    return v;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:159:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final h = Heldflow_class_method_arg_string__dynamic_call();
    final r = h.give(a);
    sinkString(r);
  }
}

Future<void> flow_class_method_arg_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_class_method_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Heldflow_class_method_arg_string__dynamic_fn {
  String give(String v) {
    p('fixture.dart:177:10 Heldflow_class_method_arg_string__dynamic_fn.give');
    return v;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:183:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__dynamic_fn();
  final r = h.give(a);
  sinkString(r);
}

Future<void> flow_class_method_arg_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_class_method_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Heldflow_class_method_arg_string__fn_apply {
  String give(String v) {
    p('fixture.dart:200:10 Heldflow_class_method_arg_string__fn_apply.give');
    return v;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:206:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__fn_apply();
  final r = h.give(a);
  sinkString(r);
}

Future<void> flow_class_method_arg_string__fn_apply() async {
  p('fixture.dart:215:14 flow_class_method_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Heldctrl_2__dynamic_call {
  String give(String v) {
    p('fixture.dart:222:10 Heldctrl_2__dynamic_call.give');
    return v;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:229:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final h = Heldctrl_2__dynamic_call();
    final r = h.give(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Heldctrl_2__dynamic_fn {
  String give(String v) {
    p('fixture.dart:247:10 Heldctrl_2__dynamic_fn.give');
    return v;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:253:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__dynamic_fn();
  final r = h.give(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Heldctrl_2__fn_apply {
  String give(String v) {
    p('fixture.dart:270:10 Heldctrl_2__fn_apply.give');
    return v;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__fn_apply();
  final r = h.give(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_class_method_arg__dynamic_call': flow_class_method_arg__dynamic_call, 'flow_class_method_arg__dynamic_fn': flow_class_method_arg__dynamic_fn, 'flow_class_method_arg__fn_apply': flow_class_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_class_method_arg_string__dynamic_call': flow_class_method_arg_string__dynamic_call, 'flow_class_method_arg_string__dynamic_fn': flow_class_method_arg_string__dynamic_fn, 'flow_class_method_arg_string__fn_apply': flow_class_method_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
