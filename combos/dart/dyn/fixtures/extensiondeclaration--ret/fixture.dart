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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:23:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__dynamic_call();
    final r = b.add(a);
    return r;
  }
}

Future<void> flow_extension_method_arg__dynamic_call() async {
  p('fixture.dart:33:14 flow_extension_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bxflow_extension_method_arg__dynamic_fn {
  int v = 0;
}

extension BxExtflow_extension_method_arg__dynamic_fn on Bxflow_extension_method_arg__dynamic_fn {
  int add(int by) {
    p('fixture.dart:46:7 BxExtflow_extension_method_arg__dynamic_fn.add');
    return v + by;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:52:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__dynamic_fn();
  final r = b.add(a);
  return r;
}

Future<void> flow_extension_method_arg__dynamic_fn() async {
  p('fixture.dart:61:14 flow_extension_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bxflow_extension_method_arg__fn_apply {
  int v = 0;
}

extension BxExtflow_extension_method_arg__fn_apply on Bxflow_extension_method_arg__fn_apply {
  int add(int by) {
    p('fixture.dart:74:7 BxExtflow_extension_method_arg__fn_apply.add');
    return v + by;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:80:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__fn_apply();
  final r = b.add(a);
  return r;
}

Future<void> flow_extension_method_arg__fn_apply() async {
  p('fixture.dart:89:14 flow_extension_method_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Bxctrl_1__dynamic_call {
  int v = 0;
}

extension BxExtctrl_1__dynamic_call on Bxctrl_1__dynamic_call {
  int add(int by) {
    p('fixture.dart:101:7 BxExtctrl_1__dynamic_call.add');
    return v + by;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:108:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__dynamic_call();
    final r = b.add(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:118:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bxctrl_1__dynamic_fn {
  int v = 0;
}

extension BxExtctrl_1__dynamic_fn on Bxctrl_1__dynamic_fn {
  int add(int by) {
    p('fixture.dart:131:7 BxExtctrl_1__dynamic_fn.add');
    return v + by;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:137:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__dynamic_fn();
  final r = b.add(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:146:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bxctrl_1__fn_apply {
  int v = 0;
}

extension BxExtctrl_1__fn_apply on Bxctrl_1__fn_apply {
  int add(int by) {
    p('fixture.dart:159:7 BxExtctrl_1__fn_apply.add');
    return v + by;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:165:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__fn_apply();
  final r = b.add(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:174:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__dynamic_call': flow_extension_method_arg__dynamic_call, 'flow_extension_method_arg__dynamic_fn': flow_extension_method_arg__dynamic_fn, 'flow_extension_method_arg__fn_apply': flow_extension_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
