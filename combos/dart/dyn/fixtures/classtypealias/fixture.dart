import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_alias_mixin_super_arg__dynamic_call.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__dynamic_call on Bsflow_alias_mixin_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:18:7 Mxflow_alias_mixin_super_arg__dynamic_call.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__dynamic_call = Bsflow_alias_mixin_super_arg__dynamic_call with Mxflow_alias_mixin_super_arg__dynamic_call;

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:26:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__dynamic_call();
    final r = h.pass(a);
    sink(r);
  }
}

Future<void> flow_alias_mixin_super_arg__dynamic_call() async {
  p('fixture.dart:36:14 flow_alias_mixin_super_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Bsflow_alias_mixin_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:44:7 Bsflow_alias_mixin_super_arg__dynamic_fn.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__dynamic_fn on Bsflow_alias_mixin_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:50:7 Mxflow_alias_mixin_super_arg__dynamic_fn.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__dynamic_fn = Bsflow_alias_mixin_super_arg__dynamic_fn with Mxflow_alias_mixin_super_arg__dynamic_fn;

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__dynamic_fn();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__dynamic_fn() async {
  p('fixture.dart:66:14 flow_alias_mixin_super_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Bsflow_alias_mixin_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:74:7 Bsflow_alias_mixin_super_arg__fn_apply.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__fn_apply on Bsflow_alias_mixin_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:80:7 Mxflow_alias_mixin_super_arg__fn_apply.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__fn_apply = Bsflow_alias_mixin_super_arg__fn_apply with Mxflow_alias_mixin_super_arg__fn_apply;

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:87:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__fn_apply();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__fn_apply() async {
  p('fixture.dart:96:14 flow_alias_mixin_super_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Bsctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:103:7 Bsctrl_1__dynamic_call.pass');
    return v;
  }
}
mixin Mxctrl_1__dynamic_call on Bsctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:109:7 Mxctrl_1__dynamic_call.pass');
    return super.pass(v);
  }
}
class ABctrl_1__dynamic_call = Bsctrl_1__dynamic_call with Mxctrl_1__dynamic_call;

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:117:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__dynamic_call();
    final r = h.pass(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Bsctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:135:7 Bsctrl_1__dynamic_fn.pass');
    return v;
  }
}
mixin Mxctrl_1__dynamic_fn on Bsctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:141:7 Mxctrl_1__dynamic_fn.pass');
    return super.pass(v);
  }
}
class ABctrl_1__dynamic_fn = Bsctrl_1__dynamic_fn with Mxctrl_1__dynamic_fn;

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__dynamic_fn();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:157:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Bsctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:165:7 Bsctrl_1__fn_apply.pass');
    return v;
  }
}
mixin Mxctrl_1__fn_apply on Bsctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:171:7 Mxctrl_1__fn_apply.pass');
    return super.pass(v);
  }
}
class ABctrl_1__fn_apply = Bsctrl_1__fn_apply with Mxctrl_1__fn_apply;

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:178:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__fn_apply();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:187:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Bsflow_alias_mixin_super_arg_string__dynamic_call {
  String pass(String v) {
    p('fixture.dart:194:10 Bsflow_alias_mixin_super_arg_string__dynamic_call.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__dynamic_call on Bsflow_alias_mixin_super_arg_string__dynamic_call {
  String pass(String v) {
    p('fixture.dart:200:10 Mxflow_alias_mixin_super_arg_string__dynamic_call.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__dynamic_call = Bsflow_alias_mixin_super_arg_string__dynamic_call with Mxflow_alias_mixin_super_arg_string__dynamic_call;

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:208:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final h = ABflow_alias_mixin_super_arg_string__dynamic_call();
    final r = h.pass(a);
    sinkString(r);
  }
}

Future<void> flow_alias_mixin_super_arg_string__dynamic_call() async {
  p('fixture.dart:218:14 flow_alias_mixin_super_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:226:10 Bsflow_alias_mixin_super_arg_string__dynamic_fn.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__dynamic_fn on Bsflow_alias_mixin_super_arg_string__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:232:10 Mxflow_alias_mixin_super_arg_string__dynamic_fn.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__dynamic_fn = Bsflow_alias_mixin_super_arg_string__dynamic_fn with Mxflow_alias_mixin_super_arg_string__dynamic_fn;

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:239:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__dynamic_fn();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__dynamic_fn() async {
  p('fixture.dart:248:14 flow_alias_mixin_super_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__fn_apply {
  String pass(String v) {
    p('fixture.dart:256:10 Bsflow_alias_mixin_super_arg_string__fn_apply.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__fn_apply on Bsflow_alias_mixin_super_arg_string__fn_apply {
  String pass(String v) {
    p('fixture.dart:262:10 Mxflow_alias_mixin_super_arg_string__fn_apply.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__fn_apply = Bsflow_alias_mixin_super_arg_string__fn_apply with Mxflow_alias_mixin_super_arg_string__fn_apply;

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:269:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__fn_apply();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__fn_apply() async {
  p('fixture.dart:278:14 flow_alias_mixin_super_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Bsctrl_2__dynamic_call {
  String pass(String v) {
    p('fixture.dart:285:10 Bsctrl_2__dynamic_call.pass');
    return v;
  }
}
mixin Mxctrl_2__dynamic_call on Bsctrl_2__dynamic_call {
  String pass(String v) {
    p('fixture.dart:291:10 Mxctrl_2__dynamic_call.pass');
    return super.pass(v);
  }
}
class ABctrl_2__dynamic_call = Bsctrl_2__dynamic_call with Mxctrl_2__dynamic_call;

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:299:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final h = ABctrl_2__dynamic_call();
    final r = h.pass(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:309:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Bsctrl_2__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:317:10 Bsctrl_2__dynamic_fn.pass');
    return v;
  }
}
mixin Mxctrl_2__dynamic_fn on Bsctrl_2__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:323:10 Mxctrl_2__dynamic_fn.pass');
    return super.pass(v);
  }
}
class ABctrl_2__dynamic_fn = Bsctrl_2__dynamic_fn with Mxctrl_2__dynamic_fn;

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:330:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__dynamic_fn();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:339:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Bsctrl_2__fn_apply {
  String pass(String v) {
    p('fixture.dart:347:10 Bsctrl_2__fn_apply.pass');
    return v;
  }
}
mixin Mxctrl_2__fn_apply on Bsctrl_2__fn_apply {
  String pass(String v) {
    p('fixture.dart:353:10 Mxctrl_2__fn_apply.pass');
    return super.pass(v);
  }
}
class ABctrl_2__fn_apply = Bsctrl_2__fn_apply with Mxctrl_2__fn_apply;

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:360:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__fn_apply();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:369:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__dynamic_call': flow_alias_mixin_super_arg__dynamic_call, 'flow_alias_mixin_super_arg__dynamic_fn': flow_alias_mixin_super_arg__dynamic_fn, 'flow_alias_mixin_super_arg__fn_apply': flow_alias_mixin_super_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_alias_mixin_super_arg_string__dynamic_call': flow_alias_mixin_super_arg_string__dynamic_call, 'flow_alias_mixin_super_arg_string__dynamic_fn': flow_alias_mixin_super_arg_string__dynamic_fn, 'flow_alias_mixin_super_arg_string__fn_apply': flow_alias_mixin_super_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
