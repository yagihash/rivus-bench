import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain__dynamic_call {
  int v = 0;
  Cellflow_this_field_chain__dynamic_call put(int x) {
    p('fixture.dart:13:43 Cellflow_this_field_chain__dynamic_call.put');
    this.v = x;
    return this;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:21:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__dynamic_call();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  }
}

Future<void> flow_this_field_chain__dynamic_call() async {
  p('fixture.dart:32:14 flow_this_field_chain__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Cellflow_this_field_chain__dynamic_fn {
  int v = 0;
  Cellflow_this_field_chain__dynamic_fn put(int x) {
    p('fixture.dart:42:41 Cellflow_this_field_chain__dynamic_fn.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:49:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__dynamic_fn();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> flow_this_field_chain__dynamic_fn() async {
  p('fixture.dart:59:14 flow_this_field_chain__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Cellflow_this_field_chain__fn_apply {
  int v = 0;
  Cellflow_this_field_chain__fn_apply put(int x) {
    p('fixture.dart:69:39 Cellflow_this_field_chain__fn_apply.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:76:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__fn_apply();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> flow_this_field_chain__fn_apply() async {
  p('fixture.dart:86:14 flow_this_field_chain__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Cellctrl_1__dynamic_call {
  int v = 0;
  Cellctrl_1__dynamic_call put(int x) {
    p('fixture.dart:95:28 Cellctrl_1__dynamic_call.put');
    this.v = x;
    return this;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:103:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__dynamic_call();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:114:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Cellctrl_1__dynamic_fn {
  int v = 0;
  Cellctrl_1__dynamic_fn put(int x) {
    p('fixture.dart:124:26 Cellctrl_1__dynamic_fn.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:131:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__dynamic_fn();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Cellctrl_1__fn_apply {
  int v = 0;
  Cellctrl_1__fn_apply put(int x) {
    p('fixture.dart:151:24 Cellctrl_1__fn_apply.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:158:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__fn_apply();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:168:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__dynamic_call': flow_this_field_chain__dynamic_call, 'flow_this_field_chain__dynamic_fn': flow_this_field_chain__dynamic_fn, 'flow_this_field_chain__fn_apply': flow_this_field_chain__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
