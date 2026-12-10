import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bqflow_extension_on_sub_method_arg__dynamic_call {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__dynamic_call extends Bqflow_extension_on_sub_method_arg__dynamic_call {}

extension SqExtflow_extension_on_sub_method_arg__dynamic_call on Sqflow_extension_on_sub_method_arg__dynamic_call {
  int addSub(int by) {
    p('fixture.dart:18:7 SqExtflow_extension_on_sub_method_arg__dynamic_call.addSub');
    return v + by;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:25:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__dynamic_call();
    final r = s.addSub(a);
    sink(r);
  }
}

Future<void> flow_extension_on_sub_method_arg__dynamic_call() async {
  p('fixture.dart:35:14 flow_extension_on_sub_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Bqflow_extension_on_sub_method_arg__dynamic_fn {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__dynamic_fn extends Bqflow_extension_on_sub_method_arg__dynamic_fn {}

extension SqExtflow_extension_on_sub_method_arg__dynamic_fn on Sqflow_extension_on_sub_method_arg__dynamic_fn {
  int addSub(int by) {
    p('fixture.dart:49:7 SqExtflow_extension_on_sub_method_arg__dynamic_fn.addSub');
    return v + by;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__dynamic_fn();
  final r = s.addSub(a);
  sink(r);
}

Future<void> flow_extension_on_sub_method_arg__dynamic_fn() async {
  p('fixture.dart:64:14 flow_extension_on_sub_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Bqflow_extension_on_sub_method_arg__fn_apply {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__fn_apply extends Bqflow_extension_on_sub_method_arg__fn_apply {}

extension SqExtflow_extension_on_sub_method_arg__fn_apply on Sqflow_extension_on_sub_method_arg__fn_apply {
  int addSub(int by) {
    p('fixture.dart:78:7 SqExtflow_extension_on_sub_method_arg__fn_apply.addSub');
    return v + by;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__fn_apply();
  final r = s.addSub(a);
  sink(r);
}

Future<void> flow_extension_on_sub_method_arg__fn_apply() async {
  p('fixture.dart:93:14 flow_extension_on_sub_method_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Bqctrl_1__dynamic_call {
  int v = 0;
}

class Sqctrl_1__dynamic_call extends Bqctrl_1__dynamic_call {}

extension SqExtctrl_1__dynamic_call on Sqctrl_1__dynamic_call {
  int addSub(int by) {
    p('fixture.dart:106:7 SqExtctrl_1__dynamic_call.addSub');
    return v + by;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:113:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__dynamic_call();
    final r = s.addSub(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:123:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Bqctrl_1__dynamic_fn {
  int v = 0;
}

class Sqctrl_1__dynamic_fn extends Bqctrl_1__dynamic_fn {}

extension SqExtctrl_1__dynamic_fn on Sqctrl_1__dynamic_fn {
  int addSub(int by) {
    p('fixture.dart:137:7 SqExtctrl_1__dynamic_fn.addSub');
    return v + by;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:143:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__dynamic_fn();
  final r = s.addSub(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:152:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Bqctrl_1__fn_apply {
  int v = 0;
}

class Sqctrl_1__fn_apply extends Bqctrl_1__fn_apply {}

extension SqExtctrl_1__fn_apply on Sqctrl_1__fn_apply {
  int addSub(int by) {
    p('fixture.dart:166:7 SqExtctrl_1__fn_apply.addSub');
    return v + by;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:172:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__fn_apply();
  final r = s.addSub(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:181:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Bqflow_extension_on_sub_method_arg_string__dynamic_call {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__dynamic_call extends Bqflow_extension_on_sub_method_arg_string__dynamic_call {}

extension SqExtflow_extension_on_sub_method_arg_string__dynamic_call on Sqflow_extension_on_sub_method_arg_string__dynamic_call {
  String addSub(String by) {
    p('fixture.dart:194:10 SqExtflow_extension_on_sub_method_arg_string__dynamic_call.addSub');
    return v + by;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:201:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final s = Sqflow_extension_on_sub_method_arg_string__dynamic_call();
    final r = s.addSub(a);
    sinkString(r);
  }
}

Future<void> flow_extension_on_sub_method_arg_string__dynamic_call() async {
  p('fixture.dart:211:14 flow_extension_on_sub_method_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Bqflow_extension_on_sub_method_arg_string__dynamic_fn {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__dynamic_fn extends Bqflow_extension_on_sub_method_arg_string__dynamic_fn {}

extension SqExtflow_extension_on_sub_method_arg_string__dynamic_fn on Sqflow_extension_on_sub_method_arg_string__dynamic_fn {
  String addSub(String by) {
    p('fixture.dart:225:10 SqExtflow_extension_on_sub_method_arg_string__dynamic_fn.addSub');
    return v + by;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:231:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__dynamic_fn();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> flow_extension_on_sub_method_arg_string__dynamic_fn() async {
  p('fixture.dart:240:14 flow_extension_on_sub_method_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Bqflow_extension_on_sub_method_arg_string__fn_apply {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__fn_apply extends Bqflow_extension_on_sub_method_arg_string__fn_apply {}

extension SqExtflow_extension_on_sub_method_arg_string__fn_apply on Sqflow_extension_on_sub_method_arg_string__fn_apply {
  String addSub(String by) {
    p('fixture.dart:254:10 SqExtflow_extension_on_sub_method_arg_string__fn_apply.addSub');
    return v + by;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:260:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__fn_apply();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> flow_extension_on_sub_method_arg_string__fn_apply() async {
  p('fixture.dart:269:14 flow_extension_on_sub_method_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Bqctrl_2__dynamic_call {
  String v = "";
}

class Sqctrl_2__dynamic_call extends Bqctrl_2__dynamic_call {}

extension SqExtctrl_2__dynamic_call on Sqctrl_2__dynamic_call {
  String addSub(String by) {
    p('fixture.dart:282:10 SqExtctrl_2__dynamic_call.addSub');
    return v + by;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:289:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final s = Sqctrl_2__dynamic_call();
    final r = s.addSub(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:299:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Bqctrl_2__dynamic_fn {
  String v = "";
}

class Sqctrl_2__dynamic_fn extends Bqctrl_2__dynamic_fn {}

extension SqExtctrl_2__dynamic_fn on Sqctrl_2__dynamic_fn {
  String addSub(String by) {
    p('fixture.dart:313:10 SqExtctrl_2__dynamic_fn.addSub');
    return v + by;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:319:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__dynamic_fn();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:328:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Bqctrl_2__fn_apply {
  String v = "";
}

class Sqctrl_2__fn_apply extends Bqctrl_2__fn_apply {}

extension SqExtctrl_2__fn_apply on Sqctrl_2__fn_apply {
  String addSub(String by) {
    p('fixture.dart:342:10 SqExtctrl_2__fn_apply.addSub');
    return v + by;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:348:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__fn_apply();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:357:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__dynamic_call': flow_extension_on_sub_method_arg__dynamic_call, 'flow_extension_on_sub_method_arg__dynamic_fn': flow_extension_on_sub_method_arg__dynamic_fn, 'flow_extension_on_sub_method_arg__fn_apply': flow_extension_on_sub_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_extension_on_sub_method_arg_string__dynamic_call': flow_extension_on_sub_method_arg_string__dynamic_call, 'flow_extension_on_sub_method_arg_string__dynamic_fn': flow_extension_on_sub_method_arg_string__dynamic_fn, 'flow_extension_on_sub_method_arg_string__fn_apply': flow_extension_on_sub_method_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
