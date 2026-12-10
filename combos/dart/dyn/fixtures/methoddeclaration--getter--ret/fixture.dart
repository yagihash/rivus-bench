import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gtflow_getter_field_result__dynamic_call {
  int s = 0;
  int get g {
    p('fixture.dart:13:11 Gtflow_getter_field_result__dynamic_call.g');
    return s;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:20:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__dynamic_call();
    o.s = a;
    final r = o.g;
    return r;
  }
}

Future<void> flow_getter_field_result__dynamic_call() async {
  p('fixture.dart:31:14 flow_getter_field_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Gtflow_getter_field_result__dynamic_fn {
  int s = 0;
  int get g {
    p('fixture.dart:41:11 Gtflow_getter_field_result__dynamic_fn.g');
    return s;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:47:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__dynamic_fn();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> flow_getter_field_result__dynamic_fn() async {
  p('fixture.dart:57:14 flow_getter_field_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Gtflow_getter_field_result__fn_apply {
  int s = 0;
  int get g {
    p('fixture.dart:67:11 Gtflow_getter_field_result__fn_apply.g');
    return s;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:73:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__fn_apply();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> flow_getter_field_result__fn_apply() async {
  p('fixture.dart:83:14 flow_getter_field_result__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Gtctrl_1__dynamic_call {
  int s = 0;
  int get g {
    p('fixture.dart:92:11 Gtctrl_1__dynamic_call.g');
    return s;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:99:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__dynamic_call();
    o.s = a;
    final r = o.g;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:110:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Gtctrl_1__dynamic_fn {
  int s = 0;
  int get g {
    p('fixture.dart:120:11 Gtctrl_1__dynamic_fn.g');
    return s;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:126:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__dynamic_fn();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:136:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Gtctrl_1__fn_apply {
  int s = 0;
  int get g {
    p('fixture.dart:146:11 Gtctrl_1__fn_apply.g');
    return s;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:152:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__fn_apply();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:162:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result__dynamic_call': flow_getter_field_result__dynamic_call, 'flow_getter_field_result__dynamic_fn': flow_getter_field_result__dynamic_fn, 'flow_getter_field_result__fn_apply': flow_getter_field_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
