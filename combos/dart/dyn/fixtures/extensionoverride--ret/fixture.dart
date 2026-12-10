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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:23:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__dynamic_call();
    b.v = a;
    final r = EoExtflow_extension_override_getter__dynamic_call(b).peek;
    return r;
  }
}

Future<void> flow_extension_override_getter__dynamic_call() async {
  p('fixture.dart:34:14 flow_extension_override_getter__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Eoflow_extension_override_getter__dynamic_fn {
  int v = 0;
}

extension EoExtflow_extension_override_getter__dynamic_fn on Eoflow_extension_override_getter__dynamic_fn {
  int get peek {
    p('fixture.dart:47:11 EoExtflow_extension_override_getter__dynamic_fn.peek');
    return v;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:53:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__dynamic_fn();
  b.v = a;
  final r = EoExtflow_extension_override_getter__dynamic_fn(b).peek;
  return r;
}

Future<void> flow_extension_override_getter__dynamic_fn() async {
  p('fixture.dart:63:14 flow_extension_override_getter__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Eoflow_extension_override_getter__fn_apply {
  int v = 0;
}

extension EoExtflow_extension_override_getter__fn_apply on Eoflow_extension_override_getter__fn_apply {
  int get peek {
    p('fixture.dart:76:11 EoExtflow_extension_override_getter__fn_apply.peek');
    return v;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:82:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__fn_apply();
  b.v = a;
  final r = EoExtflow_extension_override_getter__fn_apply(b).peek;
  return r;
}

Future<void> flow_extension_override_getter__fn_apply() async {
  p('fixture.dart:92:14 flow_extension_override_getter__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Eoctrl_1__dynamic_call {
  int v = 0;
}

extension EoExtctrl_1__dynamic_call on Eoctrl_1__dynamic_call {
  int get peek {
    p('fixture.dart:104:11 EoExtctrl_1__dynamic_call.peek');
    return v;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:111:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__dynamic_call();
    b.v = a;
    final r = EoExtctrl_1__dynamic_call(b).peek;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Eoctrl_1__dynamic_fn {
  int v = 0;
}

extension EoExtctrl_1__dynamic_fn on Eoctrl_1__dynamic_fn {
  int get peek {
    p('fixture.dart:135:11 EoExtctrl_1__dynamic_fn.peek');
    return v;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:141:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__dynamic_fn();
  b.v = a;
  final r = EoExtctrl_1__dynamic_fn(b).peek;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:151:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Eoctrl_1__fn_apply {
  int v = 0;
}

extension EoExtctrl_1__fn_apply on Eoctrl_1__fn_apply {
  int get peek {
    p('fixture.dart:164:11 EoExtctrl_1__fn_apply.peek');
    return v;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:170:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__fn_apply();
  b.v = a;
  final r = EoExtctrl_1__fn_apply(b).peek;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:180:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__dynamic_call': flow_extension_override_getter__dynamic_call, 'flow_extension_override_getter__dynamic_fn': flow_extension_override_getter__dynamic_fn, 'flow_extension_override_getter__fn_apply': flow_extension_override_getter__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
