import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Wmflow_mixin_super_arg__dynamic_call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__dynamic_call with Wmflow_mixin_super_arg__dynamic_call {}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:21:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__dynamic_call();
    final r = h.pass(a);
    sink(r);
  }
}

Future<void> flow_mixin_super_arg__dynamic_call() async {
  p('fixture.dart:31:14 flow_mixin_super_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

mixin Wmflow_mixin_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:39:7 Wmflow_mixin_super_arg__dynamic_fn.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__dynamic_fn with Wmflow_mixin_super_arg__dynamic_fn {}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__dynamic_fn();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_super_arg__dynamic_fn() async {
  p('fixture.dart:56:14 flow_mixin_super_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

mixin Wmflow_mixin_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:64:7 Wmflow_mixin_super_arg__fn_apply.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__fn_apply with Wmflow_mixin_super_arg__fn_apply {}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:72:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__fn_apply();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_super_arg__fn_apply() async {
  p('fixture.dart:81:14 flow_mixin_super_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

mixin Wmctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:88:7 Wmctrl_1__dynamic_call.pass');
    return v;
  }
}

class Whctrl_1__dynamic_call with Wmctrl_1__dynamic_call {}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:97:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__dynamic_call();
    final r = h.pass(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

mixin Wmctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:115:7 Wmctrl_1__dynamic_fn.pass');
    return v;
  }
}

class Whctrl_1__dynamic_fn with Wmctrl_1__dynamic_fn {}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:123:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__dynamic_fn();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:132:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

mixin Wmctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:140:7 Wmctrl_1__fn_apply.pass');
    return v;
  }
}

class Whctrl_1__fn_apply with Wmctrl_1__fn_apply {}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__fn_apply();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:157:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

mixin Wmflow_mixin_super_arg_string__dynamic_call {
  String pass(String v) {
    p('fixture.dart:164:10 Wmflow_mixin_super_arg_string__dynamic_call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__dynamic_call with Wmflow_mixin_super_arg_string__dynamic_call {}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:173:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final h = Whflow_mixin_super_arg_string__dynamic_call();
    final r = h.pass(a);
    sinkString(r);
  }
}

Future<void> flow_mixin_super_arg_string__dynamic_call() async {
  p('fixture.dart:183:14 flow_mixin_super_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

mixin Wmflow_mixin_super_arg_string__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:191:10 Wmflow_mixin_super_arg_string__dynamic_fn.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__dynamic_fn with Wmflow_mixin_super_arg_string__dynamic_fn {}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:199:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__dynamic_fn();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_super_arg_string__dynamic_fn() async {
  p('fixture.dart:208:14 flow_mixin_super_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

mixin Wmflow_mixin_super_arg_string__fn_apply {
  String pass(String v) {
    p('fixture.dart:216:10 Wmflow_mixin_super_arg_string__fn_apply.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__fn_apply with Wmflow_mixin_super_arg_string__fn_apply {}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:224:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__fn_apply();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_super_arg_string__fn_apply() async {
  p('fixture.dart:233:14 flow_mixin_super_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

mixin Wmctrl_2__dynamic_call {
  String pass(String v) {
    p('fixture.dart:240:10 Wmctrl_2__dynamic_call.pass');
    return v;
  }
}

class Whctrl_2__dynamic_call with Wmctrl_2__dynamic_call {}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:249:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final h = Whctrl_2__dynamic_call();
    final r = h.pass(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:259:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

mixin Wmctrl_2__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:267:10 Wmctrl_2__dynamic_fn.pass');
    return v;
  }
}

class Whctrl_2__dynamic_fn with Wmctrl_2__dynamic_fn {}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:275:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__dynamic_fn();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:284:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

mixin Wmctrl_2__fn_apply {
  String pass(String v) {
    p('fixture.dart:292:10 Wmctrl_2__fn_apply.pass');
    return v;
  }
}

class Whctrl_2__fn_apply with Wmctrl_2__fn_apply {}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:300:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__fn_apply();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:309:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__dynamic_call': flow_mixin_super_arg__dynamic_call, 'flow_mixin_super_arg__dynamic_fn': flow_mixin_super_arg__dynamic_fn, 'flow_mixin_super_arg__fn_apply': flow_mixin_super_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_mixin_super_arg_string__dynamic_call': flow_mixin_super_arg_string__dynamic_call, 'flow_mixin_super_arg_string__dynamic_fn': flow_mixin_super_arg_string__dynamic_fn, 'flow_mixin_super_arg_string__fn_apply': flow_mixin_super_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
