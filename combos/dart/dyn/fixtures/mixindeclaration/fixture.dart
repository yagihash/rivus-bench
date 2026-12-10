import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg__dynamic_call {
  int pass(int x) {
    p('fixture.dart:12:7 Passflow_mixin_method_arg__dynamic_call.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__dynamic_call with Passflow_mixin_method_arg__dynamic_call {}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__dynamic_call();
    final r = h.pass(a);
    sink(r);
  }
}

Future<void> flow_mixin_method_arg__dynamic_call() async {
  p('fixture.dart:30:14 flow_mixin_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

mixin Passflow_mixin_method_arg__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:38:7 Passflow_mixin_method_arg__dynamic_fn.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__dynamic_fn with Passflow_mixin_method_arg__dynamic_fn {}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__dynamic_fn();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_method_arg__dynamic_fn() async {
  p('fixture.dart:54:14 flow_mixin_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

mixin Passflow_mixin_method_arg__fn_apply {
  int pass(int x) {
    p('fixture.dart:62:7 Passflow_mixin_method_arg__fn_apply.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__fn_apply with Passflow_mixin_method_arg__fn_apply {}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:69:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__fn_apply();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_method_arg__fn_apply() async {
  p('fixture.dart:78:14 flow_mixin_method_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

mixin Passctrl_1__dynamic_call {
  int pass(int x) {
    p('fixture.dart:85:7 Passctrl_1__dynamic_call.pass');
    return x;
  }
}
class Hostctrl_1__dynamic_call with Passctrl_1__dynamic_call {}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:93:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__dynamic_call();
    final r = h.pass(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:103:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

mixin Passctrl_1__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:111:7 Passctrl_1__dynamic_fn.pass');
    return x;
  }
}
class Hostctrl_1__dynamic_fn with Passctrl_1__dynamic_fn {}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:118:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__dynamic_fn();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

mixin Passctrl_1__fn_apply {
  int pass(int x) {
    p('fixture.dart:135:7 Passctrl_1__fn_apply.pass');
    return x;
  }
}
class Hostctrl_1__fn_apply with Passctrl_1__fn_apply {}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:142:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__fn_apply();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:151:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

mixin Passflow_mixin_method_arg_string__dynamic_call {
  String pass(String x) {
    p('fixture.dart:158:10 Passflow_mixin_method_arg_string__dynamic_call.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__dynamic_call with Passflow_mixin_method_arg_string__dynamic_call {}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:166:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final h = Hostflow_mixin_method_arg_string__dynamic_call();
    final r = h.pass(a);
    sinkString(r);
  }
}

Future<void> flow_mixin_method_arg_string__dynamic_call() async {
  p('fixture.dart:176:14 flow_mixin_method_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

mixin Passflow_mixin_method_arg_string__dynamic_fn {
  String pass(String x) {
    p('fixture.dart:184:10 Passflow_mixin_method_arg_string__dynamic_fn.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__dynamic_fn with Passflow_mixin_method_arg_string__dynamic_fn {}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:191:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__dynamic_fn();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__dynamic_fn() async {
  p('fixture.dart:200:14 flow_mixin_method_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

mixin Passflow_mixin_method_arg_string__fn_apply {
  String pass(String x) {
    p('fixture.dart:208:10 Passflow_mixin_method_arg_string__fn_apply.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__fn_apply with Passflow_mixin_method_arg_string__fn_apply {}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:215:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__fn_apply();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__fn_apply() async {
  p('fixture.dart:224:14 flow_mixin_method_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

mixin Passctrl_2__dynamic_call {
  String pass(String x) {
    p('fixture.dart:231:10 Passctrl_2__dynamic_call.pass');
    return x;
  }
}
class Hostctrl_2__dynamic_call with Passctrl_2__dynamic_call {}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:239:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final h = Hostctrl_2__dynamic_call();
    final r = h.pass(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:249:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

mixin Passctrl_2__dynamic_fn {
  String pass(String x) {
    p('fixture.dart:257:10 Passctrl_2__dynamic_fn.pass');
    return x;
  }
}
class Hostctrl_2__dynamic_fn with Passctrl_2__dynamic_fn {}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:264:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__dynamic_fn();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:273:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

mixin Passctrl_2__fn_apply {
  String pass(String x) {
    p('fixture.dart:281:10 Passctrl_2__fn_apply.pass');
    return x;
  }
}
class Hostctrl_2__fn_apply with Passctrl_2__fn_apply {}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:288:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__fn_apply();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:297:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__dynamic_call': flow_mixin_method_arg__dynamic_call, 'flow_mixin_method_arg__dynamic_fn': flow_mixin_method_arg__dynamic_fn, 'flow_mixin_method_arg__fn_apply': flow_mixin_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_mixin_method_arg_string__dynamic_call': flow_mixin_method_arg_string__dynamic_call, 'flow_mixin_method_arg_string__dynamic_fn': flow_mixin_method_arg_string__dynamic_fn, 'flow_mixin_method_arg_string__fn_apply': flow_mixin_method_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
