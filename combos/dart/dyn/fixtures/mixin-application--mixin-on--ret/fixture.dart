import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Boflow_mixin_on__dynamic_call {
  int core(int v) {
    p('fixture.dart:12:7 Boflow_mixin_on__dynamic_call.core');
    return v;
  }
}

mixin Rcflow_mixin_on__dynamic_call on Boflow_mixin_on__dynamic_call {
  int reach(int v) {
    p('fixture.dart:19:7 Rcflow_mixin_on__dynamic_call.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__dynamic_call extends Boflow_mixin_on__dynamic_call with Rcflow_mixin_on__dynamic_call {}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:28:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__dynamic_call();
    final r = h.reach(a);
    return r;
  }
}

Future<void> flow_mixin_on__dynamic_call() async {
  p('fixture.dart:38:14 flow_mixin_on__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Boflow_mixin_on__dynamic_fn {
  int core(int v) {
    p('fixture.dart:47:7 Boflow_mixin_on__dynamic_fn.core');
    return v;
  }
}

mixin Rcflow_mixin_on__dynamic_fn on Boflow_mixin_on__dynamic_fn {
  int reach(int v) {
    p('fixture.dart:54:7 Rcflow_mixin_on__dynamic_fn.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__dynamic_fn extends Boflow_mixin_on__dynamic_fn with Rcflow_mixin_on__dynamic_fn {}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__dynamic_fn();
  final r = h.reach(a);
  return r;
}

Future<void> flow_mixin_on__dynamic_fn() async {
  p('fixture.dart:71:14 flow_mixin_on__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Boflow_mixin_on__fn_apply {
  int core(int v) {
    p('fixture.dart:80:7 Boflow_mixin_on__fn_apply.core');
    return v;
  }
}

mixin Rcflow_mixin_on__fn_apply on Boflow_mixin_on__fn_apply {
  int reach(int v) {
    p('fixture.dart:87:7 Rcflow_mixin_on__fn_apply.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__fn_apply extends Boflow_mixin_on__fn_apply with Rcflow_mixin_on__fn_apply {}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:95:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__fn_apply();
  final r = h.reach(a);
  return r;
}

Future<void> flow_mixin_on__fn_apply() async {
  p('fixture.dart:104:14 flow_mixin_on__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Boctrl_1__dynamic_call {
  int core(int v) {
    p('fixture.dart:112:7 Boctrl_1__dynamic_call.core');
    return v;
  }
}

mixin Rcctrl_1__dynamic_call on Boctrl_1__dynamic_call {
  int reach(int v) {
    p('fixture.dart:119:7 Rcctrl_1__dynamic_call.reach');
    return core(v);
  }
}

class Hoctrl_1__dynamic_call extends Boctrl_1__dynamic_call with Rcctrl_1__dynamic_call {}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:128:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__dynamic_call();
    final r = h.reach(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:138:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Boctrl_1__dynamic_fn {
  int core(int v) {
    p('fixture.dart:147:7 Boctrl_1__dynamic_fn.core');
    return v;
  }
}

mixin Rcctrl_1__dynamic_fn on Boctrl_1__dynamic_fn {
  int reach(int v) {
    p('fixture.dart:154:7 Rcctrl_1__dynamic_fn.reach');
    return core(v);
  }
}

class Hoctrl_1__dynamic_fn extends Boctrl_1__dynamic_fn with Rcctrl_1__dynamic_fn {}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:162:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__dynamic_fn();
  final r = h.reach(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:171:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Boctrl_1__fn_apply {
  int core(int v) {
    p('fixture.dart:180:7 Boctrl_1__fn_apply.core');
    return v;
  }
}

mixin Rcctrl_1__fn_apply on Boctrl_1__fn_apply {
  int reach(int v) {
    p('fixture.dart:187:7 Rcctrl_1__fn_apply.reach');
    return core(v);
  }
}

class Hoctrl_1__fn_apply extends Boctrl_1__fn_apply with Rcctrl_1__fn_apply {}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:195:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__fn_apply();
  final r = h.reach(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:204:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on__dynamic_call': flow_mixin_on__dynamic_call, 'flow_mixin_on__dynamic_fn': flow_mixin_on__dynamic_fn, 'flow_mixin_on__fn_apply': flow_mixin_on__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
