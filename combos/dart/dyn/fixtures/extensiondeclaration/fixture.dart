import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_extension_method_arg__dynamic_call {
  int v = 0;
}

extension BxExtflow_extension_method_arg__dynamic_call on Bxflow_extension_method_arg__dynamic_call {
  int add(int by) {
    p('fixture.dart:16:7 BxExtflow_extension_method_arg__dynamic_call.add');
    return v + by;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:23:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__dynamic_call();
    final r = b.add(a);
    sink(r);
  }
}

Future<void> flow_extension_method_arg__dynamic_call() async {
  p('fixture.dart:33:14 flow_extension_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Bxflow_extension_method_arg__dynamic_fn {
  int v = 0;
}

extension BxExtflow_extension_method_arg__dynamic_fn on Bxflow_extension_method_arg__dynamic_fn {
  int add(int by) {
    p('fixture.dart:45:7 BxExtflow_extension_method_arg__dynamic_fn.add');
    return v + by;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__dynamic_fn();
  final r = b.add(a);
  sink(r);
}

Future<void> flow_extension_method_arg__dynamic_fn() async {
  p('fixture.dart:60:14 flow_extension_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Bxflow_extension_method_arg__fn_apply {
  int v = 0;
}

extension BxExtflow_extension_method_arg__fn_apply on Bxflow_extension_method_arg__fn_apply {
  int add(int by) {
    p('fixture.dart:72:7 BxExtflow_extension_method_arg__fn_apply.add');
    return v + by;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:78:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__fn_apply();
  final r = b.add(a);
  sink(r);
}

Future<void> flow_extension_method_arg__fn_apply() async {
  p('fixture.dart:87:14 flow_extension_method_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Bxctrl_1__dynamic_call {
  int v = 0;
}

extension BxExtctrl_1__dynamic_call on Bxctrl_1__dynamic_call {
  int add(int by) {
    p('fixture.dart:98:7 BxExtctrl_1__dynamic_call.add');
    return v + by;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:105:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__dynamic_call();
    final r = b.add(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:115:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Bxctrl_1__dynamic_fn {
  int v = 0;
}

extension BxExtctrl_1__dynamic_fn on Bxctrl_1__dynamic_fn {
  int add(int by) {
    p('fixture.dart:127:7 BxExtctrl_1__dynamic_fn.add');
    return v + by;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:133:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__dynamic_fn();
  final r = b.add(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:142:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Bxctrl_1__fn_apply {
  int v = 0;
}

extension BxExtctrl_1__fn_apply on Bxctrl_1__fn_apply {
  int add(int by) {
    p('fixture.dart:154:7 BxExtctrl_1__fn_apply.add');
    return v + by;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:160:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__fn_apply();
  final r = b.add(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:169:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Bxflow_extension_method_arg_string__dynamic_call {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__dynamic_call on Bxflow_extension_method_arg_string__dynamic_call {
  String add(String by) {
    p('fixture.dart:180:10 BxExtflow_extension_method_arg_string__dynamic_call.add');
    return v + by;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:187:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_extension_method_arg_string__dynamic_call();
    final r = b.add(a);
    sinkString(r);
  }
}

Future<void> flow_extension_method_arg_string__dynamic_call() async {
  p('fixture.dart:197:14 flow_extension_method_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Bxflow_extension_method_arg_string__dynamic_fn {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__dynamic_fn on Bxflow_extension_method_arg_string__dynamic_fn {
  String add(String by) {
    p('fixture.dart:209:10 BxExtflow_extension_method_arg_string__dynamic_fn.add');
    return v + by;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:215:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__dynamic_fn();
  final r = b.add(a);
  sinkString(r);
}

Future<void> flow_extension_method_arg_string__dynamic_fn() async {
  p('fixture.dart:224:14 flow_extension_method_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Bxflow_extension_method_arg_string__fn_apply {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__fn_apply on Bxflow_extension_method_arg_string__fn_apply {
  String add(String by) {
    p('fixture.dart:236:10 BxExtflow_extension_method_arg_string__fn_apply.add');
    return v + by;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:242:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__fn_apply();
  final r = b.add(a);
  sinkString(r);
}

Future<void> flow_extension_method_arg_string__fn_apply() async {
  p('fixture.dart:251:14 flow_extension_method_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Bxctrl_2__dynamic_call {
  String v = "";
}

extension BxExtctrl_2__dynamic_call on Bxctrl_2__dynamic_call {
  String add(String by) {
    p('fixture.dart:262:10 BxExtctrl_2__dynamic_call.add');
    return v + by;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:269:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__dynamic_call();
    final r = b.add(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:279:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Bxctrl_2__dynamic_fn {
  String v = "";
}

extension BxExtctrl_2__dynamic_fn on Bxctrl_2__dynamic_fn {
  String add(String by) {
    p('fixture.dart:291:10 BxExtctrl_2__dynamic_fn.add');
    return v + by;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:297:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__dynamic_fn();
  final r = b.add(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:306:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Bxctrl_2__fn_apply {
  String v = "";
}

extension BxExtctrl_2__fn_apply on Bxctrl_2__fn_apply {
  String add(String by) {
    p('fixture.dart:318:10 BxExtctrl_2__fn_apply.add');
    return v + by;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:324:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__fn_apply();
  final r = b.add(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:333:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__dynamic_call': flow_extension_method_arg__dynamic_call, 'flow_extension_method_arg__dynamic_fn': flow_extension_method_arg__dynamic_fn, 'flow_extension_method_arg__fn_apply': flow_extension_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_extension_method_arg_string__dynamic_call': flow_extension_method_arg_string__dynamic_call, 'flow_extension_method_arg_string__dynamic_fn': flow_extension_method_arg_string__dynamic_fn, 'flow_extension_method_arg_string__fn_apply': flow_extension_method_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
