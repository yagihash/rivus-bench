import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_mixin_on_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_mixin_on_super_arg__dynamic_call.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__dynamic_call on Bsflow_mixin_on_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:19:7 Moflow_mixin_on_super_arg__dynamic_call.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__dynamic_call extends Bsflow_mixin_on_super_arg__dynamic_call with Moflow_mixin_on_super_arg__dynamic_call {}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:28:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> flow_mixin_on_super_arg__dynamic_call() async {
  p('fixture.dart:38:14 flow_mixin_on_super_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:47:7 Bsflow_mixin_on_super_arg__dynamic_fn.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__dynamic_fn on Bsflow_mixin_on_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:54:7 Moflow_mixin_on_super_arg__dynamic_fn.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__dynamic_fn extends Bsflow_mixin_on_super_arg__dynamic_fn with Moflow_mixin_on_super_arg__dynamic_fn {}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_on_super_arg__dynamic_fn() async {
  p('fixture.dart:71:14 flow_mixin_on_super_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:80:7 Bsflow_mixin_on_super_arg__fn_apply.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__fn_apply on Bsflow_mixin_on_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:87:7 Moflow_mixin_on_super_arg__fn_apply.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__fn_apply extends Bsflow_mixin_on_super_arg__fn_apply with Moflow_mixin_on_super_arg__fn_apply {}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:95:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_on_super_arg__fn_apply() async {
  p('fixture.dart:104:14 flow_mixin_on_super_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Bsctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:112:7 Bsctrl_1__dynamic_call.pass');
    return v;
  }
}

mixin Moctrl_1__dynamic_call on Bsctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:119:7 Moctrl_1__dynamic_call.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__dynamic_call extends Bsctrl_1__dynamic_call with Moctrl_1__dynamic_call {}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:128:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__dynamic_call();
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

class Bsctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:147:7 Bsctrl_1__dynamic_fn.pass');
    return v;
  }
}

mixin Moctrl_1__dynamic_fn on Bsctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:154:7 Moctrl_1__dynamic_fn.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__dynamic_fn extends Bsctrl_1__dynamic_fn with Moctrl_1__dynamic_fn {}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:162:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__dynamic_fn();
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

class Bsctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:180:7 Bsctrl_1__fn_apply.pass');
    return v;
  }
}

mixin Moctrl_1__fn_apply on Bsctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:187:7 Moctrl_1__fn_apply.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__fn_apply extends Bsctrl_1__fn_apply with Moctrl_1__fn_apply {}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:195:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:204:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg__dynamic_call': flow_mixin_on_super_arg__dynamic_call, 'flow_mixin_on_super_arg__dynamic_fn': flow_mixin_on_super_arg__dynamic_fn, 'flow_mixin_on_super_arg__fn_apply': flow_mixin_on_super_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
