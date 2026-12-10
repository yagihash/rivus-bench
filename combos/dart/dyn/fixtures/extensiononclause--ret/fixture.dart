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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:25:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__dynamic_call();
    final r = s.addSub(a);
    return r;
  }
}

Future<void> flow_extension_on_sub_method_arg__dynamic_call() async {
  p('fixture.dart:35:14 flow_extension_on_sub_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bqflow_extension_on_sub_method_arg__dynamic_fn {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__dynamic_fn extends Bqflow_extension_on_sub_method_arg__dynamic_fn {}

extension SqExtflow_extension_on_sub_method_arg__dynamic_fn on Sqflow_extension_on_sub_method_arg__dynamic_fn {
  int addSub(int by) {
    p('fixture.dart:50:7 SqExtflow_extension_on_sub_method_arg__dynamic_fn.addSub');
    return v + by;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:56:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__dynamic_fn();
  final r = s.addSub(a);
  return r;
}

Future<void> flow_extension_on_sub_method_arg__dynamic_fn() async {
  p('fixture.dart:65:14 flow_extension_on_sub_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bqflow_extension_on_sub_method_arg__fn_apply {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__fn_apply extends Bqflow_extension_on_sub_method_arg__fn_apply {}

extension SqExtflow_extension_on_sub_method_arg__fn_apply on Sqflow_extension_on_sub_method_arg__fn_apply {
  int addSub(int by) {
    p('fixture.dart:80:7 SqExtflow_extension_on_sub_method_arg__fn_apply.addSub');
    return v + by;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:86:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__fn_apply();
  final r = s.addSub(a);
  return r;
}

Future<void> flow_extension_on_sub_method_arg__fn_apply() async {
  p('fixture.dart:95:14 flow_extension_on_sub_method_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Bqctrl_1__dynamic_call {
  int v = 0;
}

class Sqctrl_1__dynamic_call extends Bqctrl_1__dynamic_call {}

extension SqExtctrl_1__dynamic_call on Sqctrl_1__dynamic_call {
  int addSub(int by) {
    p('fixture.dart:109:7 SqExtctrl_1__dynamic_call.addSub');
    return v + by;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:116:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__dynamic_call();
    final r = s.addSub(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bqctrl_1__dynamic_fn {
  int v = 0;
}

class Sqctrl_1__dynamic_fn extends Bqctrl_1__dynamic_fn {}

extension SqExtctrl_1__dynamic_fn on Sqctrl_1__dynamic_fn {
  int addSub(int by) {
    p('fixture.dart:141:7 SqExtctrl_1__dynamic_fn.addSub');
    return v + by;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:147:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__dynamic_fn();
  final r = s.addSub(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:156:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bqctrl_1__fn_apply {
  int v = 0;
}

class Sqctrl_1__fn_apply extends Bqctrl_1__fn_apply {}

extension SqExtctrl_1__fn_apply on Sqctrl_1__fn_apply {
  int addSub(int by) {
    p('fixture.dart:171:7 SqExtctrl_1__fn_apply.addSub');
    return v + by;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__fn_apply();
  final r = s.addSub(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:186:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__dynamic_call': flow_extension_on_sub_method_arg__dynamic_call, 'flow_extension_on_sub_method_arg__dynamic_fn': flow_extension_on_sub_method_arg__dynamic_fn, 'flow_extension_on_sub_method_arg__fn_apply': flow_extension_on_sub_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
