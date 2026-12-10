import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__dynamic_call {
  int pass(int x) {
    p('fixture.dart:12:7 Upflow_super_method_arg__dynamic_call.pass');
    return x;
  }
}
class Downflow_super_method_arg__dynamic_call extends Upflow_super_method_arg__dynamic_call {
  @override
  int pass(int x) {
    p('fixture.dart:19:7 Downflow_super_method_arg__dynamic_call.pass');
    return super.pass(x);
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:26:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__dynamic_call();
    final r = o.pass(a);
    sink(r);
  }
}

Future<void> flow_super_method_arg__dynamic_call() async {
  p('fixture.dart:36:14 flow_super_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Upflow_super_method_arg__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:44:7 Upflow_super_method_arg__dynamic_fn.pass');
    return x;
  }
}
class Downflow_super_method_arg__dynamic_fn extends Upflow_super_method_arg__dynamic_fn {
  @override
  int pass(int x) {
    p('fixture.dart:51:7 Downflow_super_method_arg__dynamic_fn.pass');
    return super.pass(x);
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__dynamic_fn();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_super_method_arg__dynamic_fn() async {
  p('fixture.dart:66:14 flow_super_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Upflow_super_method_arg__fn_apply {
  int pass(int x) {
    p('fixture.dart:74:7 Upflow_super_method_arg__fn_apply.pass');
    return x;
  }
}
class Downflow_super_method_arg__fn_apply extends Upflow_super_method_arg__fn_apply {
  @override
  int pass(int x) {
    p('fixture.dart:81:7 Downflow_super_method_arg__fn_apply.pass');
    return super.pass(x);
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:87:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__fn_apply();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_super_method_arg__fn_apply() async {
  p('fixture.dart:96:14 flow_super_method_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Upctrl_1__dynamic_call {
  int pass(int x) {
    p('fixture.dart:103:7 Upctrl_1__dynamic_call.pass');
    return x;
  }
}
class Downctrl_1__dynamic_call extends Upctrl_1__dynamic_call {
  @override
  int pass(int x) {
    p('fixture.dart:110:7 Downctrl_1__dynamic_call.pass');
    return super.pass(x);
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:117:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__dynamic_call();
    final r = o.pass(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Upctrl_1__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:135:7 Upctrl_1__dynamic_fn.pass');
    return x;
  }
}
class Downctrl_1__dynamic_fn extends Upctrl_1__dynamic_fn {
  @override
  int pass(int x) {
    p('fixture.dart:142:7 Downctrl_1__dynamic_fn.pass');
    return super.pass(x);
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__dynamic_fn();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:157:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Upctrl_1__fn_apply {
  int pass(int x) {
    p('fixture.dart:165:7 Upctrl_1__fn_apply.pass');
    return x;
  }
}
class Downctrl_1__fn_apply extends Upctrl_1__fn_apply {
  @override
  int pass(int x) {
    p('fixture.dart:172:7 Downctrl_1__fn_apply.pass');
    return super.pass(x);
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:178:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__fn_apply();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:187:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Upflow_super_method_arg_string__dynamic_call {
  String pass(String x) {
    p('fixture.dart:194:10 Upflow_super_method_arg_string__dynamic_call.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__dynamic_call extends Upflow_super_method_arg_string__dynamic_call {
  @override
  String pass(String x) {
    p('fixture.dart:201:10 Downflow_super_method_arg_string__dynamic_call.pass');
    return super.pass(x);
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:208:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_super_method_arg_string__dynamic_call();
    final r = o.pass(a);
    sinkString(r);
  }
}

Future<void> flow_super_method_arg_string__dynamic_call() async {
  p('fixture.dart:218:14 flow_super_method_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Upflow_super_method_arg_string__dynamic_fn {
  String pass(String x) {
    p('fixture.dart:226:10 Upflow_super_method_arg_string__dynamic_fn.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__dynamic_fn extends Upflow_super_method_arg_string__dynamic_fn {
  @override
  String pass(String x) {
    p('fixture.dart:233:10 Downflow_super_method_arg_string__dynamic_fn.pass');
    return super.pass(x);
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:239:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__dynamic_fn();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__dynamic_fn() async {
  p('fixture.dart:248:14 flow_super_method_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Upflow_super_method_arg_string__fn_apply {
  String pass(String x) {
    p('fixture.dart:256:10 Upflow_super_method_arg_string__fn_apply.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__fn_apply extends Upflow_super_method_arg_string__fn_apply {
  @override
  String pass(String x) {
    p('fixture.dart:263:10 Downflow_super_method_arg_string__fn_apply.pass');
    return super.pass(x);
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:269:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__fn_apply();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__fn_apply() async {
  p('fixture.dart:278:14 flow_super_method_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Upctrl_2__dynamic_call {
  String pass(String x) {
    p('fixture.dart:285:10 Upctrl_2__dynamic_call.pass');
    return x;
  }
}
class Downctrl_2__dynamic_call extends Upctrl_2__dynamic_call {
  @override
  String pass(String x) {
    p('fixture.dart:292:10 Downctrl_2__dynamic_call.pass');
    return super.pass(x);
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:299:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__dynamic_call();
    final r = o.pass(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:309:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Upctrl_2__dynamic_fn {
  String pass(String x) {
    p('fixture.dart:317:10 Upctrl_2__dynamic_fn.pass');
    return x;
  }
}
class Downctrl_2__dynamic_fn extends Upctrl_2__dynamic_fn {
  @override
  String pass(String x) {
    p('fixture.dart:324:10 Downctrl_2__dynamic_fn.pass');
    return super.pass(x);
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:330:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__dynamic_fn();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:339:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Upctrl_2__fn_apply {
  String pass(String x) {
    p('fixture.dart:347:10 Upctrl_2__fn_apply.pass');
    return x;
  }
}
class Downctrl_2__fn_apply extends Upctrl_2__fn_apply {
  @override
  String pass(String x) {
    p('fixture.dart:354:10 Downctrl_2__fn_apply.pass');
    return super.pass(x);
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:360:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__fn_apply();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:369:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__dynamic_call': flow_super_method_arg__dynamic_call, 'flow_super_method_arg__dynamic_fn': flow_super_method_arg__dynamic_fn, 'flow_super_method_arg__fn_apply': flow_super_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_super_method_arg_string__dynamic_call': flow_super_method_arg_string__dynamic_call, 'flow_super_method_arg_string__dynamic_fn': flow_super_method_arg_string__dynamic_fn, 'flow_super_method_arg_string__fn_apply': flow_super_method_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
