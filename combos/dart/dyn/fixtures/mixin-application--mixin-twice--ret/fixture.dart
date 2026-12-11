import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Fiflow_mixin_twice__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Fiflow_mixin_twice__dynamic_call.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__dynamic_call on Fiflow_mixin_twice__dynamic_call {
  int pass(int v) {
    p('fixture.dart:19:7 Seflow_mixin_twice__dynamic_call.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__dynamic_call with Fiflow_mixin_twice__dynamic_call, Seflow_mixin_twice__dynamic_call {}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:28:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> flow_mixin_twice__dynamic_call() async {
  p('fixture.dart:38:14 flow_mixin_twice__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

mixin Fiflow_mixin_twice__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:47:7 Fiflow_mixin_twice__dynamic_fn.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__dynamic_fn on Fiflow_mixin_twice__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:54:7 Seflow_mixin_twice__dynamic_fn.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__dynamic_fn with Fiflow_mixin_twice__dynamic_fn, Seflow_mixin_twice__dynamic_fn {}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_twice__dynamic_fn() async {
  p('fixture.dart:71:14 flow_mixin_twice__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

mixin Fiflow_mixin_twice__fn_apply {
  int pass(int v) {
    p('fixture.dart:80:7 Fiflow_mixin_twice__fn_apply.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__fn_apply on Fiflow_mixin_twice__fn_apply {
  int pass(int v) {
    p('fixture.dart:87:7 Seflow_mixin_twice__fn_apply.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__fn_apply with Fiflow_mixin_twice__fn_apply, Seflow_mixin_twice__fn_apply {}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:95:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_twice__fn_apply() async {
  p('fixture.dart:104:14 flow_mixin_twice__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

mixin Fictrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:112:7 Fictrl_1__dynamic_call.pass');
    return v;
  }
}

mixin Sectrl_1__dynamic_call on Fictrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:119:7 Sectrl_1__dynamic_call.pass');
    return super.pass(v);
  }
}

class Htctrl_1__dynamic_call with Fictrl_1__dynamic_call, Sectrl_1__dynamic_call {}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:128:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__dynamic_call();
    final r = h.pass(a);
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

mixin Fictrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:147:7 Fictrl_1__dynamic_fn.pass');
    return v;
  }
}

mixin Sectrl_1__dynamic_fn on Fictrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:154:7 Sectrl_1__dynamic_fn.pass');
    return super.pass(v);
  }
}

class Htctrl_1__dynamic_fn with Fictrl_1__dynamic_fn, Sectrl_1__dynamic_fn {}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:162:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:171:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

mixin Fictrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:180:7 Fictrl_1__fn_apply.pass');
    return v;
  }
}

mixin Sectrl_1__fn_apply on Fictrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:187:7 Sectrl_1__fn_apply.pass');
    return super.pass(v);
  }
}

class Htctrl_1__fn_apply with Fictrl_1__fn_apply, Sectrl_1__fn_apply {}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:195:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:204:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_twice__dynamic_call': flow_mixin_twice__dynamic_call, 'flow_mixin_twice__dynamic_fn': flow_mixin_twice__dynamic_fn, 'flow_mixin_twice__fn_apply': flow_mixin_twice__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
