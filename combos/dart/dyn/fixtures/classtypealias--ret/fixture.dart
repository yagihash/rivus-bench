import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_alias_mixin_super_arg__dynamic_call.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__dynamic_call on Bsflow_alias_mixin_super_arg__dynamic_call {
  int pass(int v) {
    p('fixture.dart:18:7 Mxflow_alias_mixin_super_arg__dynamic_call.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__dynamic_call = Bsflow_alias_mixin_super_arg__dynamic_call with Mxflow_alias_mixin_super_arg__dynamic_call;

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:26:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> flow_alias_mixin_super_arg__dynamic_call() async {
  p('fixture.dart:36:14 flow_alias_mixin_super_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bsflow_alias_mixin_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:45:7 Bsflow_alias_mixin_super_arg__dynamic_fn.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__dynamic_fn on Bsflow_alias_mixin_super_arg__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:51:7 Mxflow_alias_mixin_super_arg__dynamic_fn.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__dynamic_fn = Bsflow_alias_mixin_super_arg__dynamic_fn with Mxflow_alias_mixin_super_arg__dynamic_fn;

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:58:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> flow_alias_mixin_super_arg__dynamic_fn() async {
  p('fixture.dart:67:14 flow_alias_mixin_super_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bsflow_alias_mixin_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:76:7 Bsflow_alias_mixin_super_arg__fn_apply.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__fn_apply on Bsflow_alias_mixin_super_arg__fn_apply {
  int pass(int v) {
    p('fixture.dart:82:7 Mxflow_alias_mixin_super_arg__fn_apply.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__fn_apply = Bsflow_alias_mixin_super_arg__fn_apply with Mxflow_alias_mixin_super_arg__fn_apply;

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:89:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> flow_alias_mixin_super_arg__fn_apply() async {
  p('fixture.dart:98:14 flow_alias_mixin_super_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Bsctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:106:7 Bsctrl_1__dynamic_call.pass');
    return v;
  }
}
mixin Mxctrl_1__dynamic_call on Bsctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:112:7 Mxctrl_1__dynamic_call.pass');
    return super.pass(v);
  }
}
class ABctrl_1__dynamic_call = Bsctrl_1__dynamic_call with Mxctrl_1__dynamic_call;

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:120:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__dynamic_call();
    final r = h.pass(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:130:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bsctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:139:7 Bsctrl_1__dynamic_fn.pass');
    return v;
  }
}
mixin Mxctrl_1__dynamic_fn on Bsctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:145:7 Mxctrl_1__dynamic_fn.pass');
    return super.pass(v);
  }
}
class ABctrl_1__dynamic_fn = Bsctrl_1__dynamic_fn with Mxctrl_1__dynamic_fn;

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:152:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__dynamic_fn();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:161:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bsctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:170:7 Bsctrl_1__fn_apply.pass');
    return v;
  }
}
mixin Mxctrl_1__fn_apply on Bsctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:176:7 Mxctrl_1__fn_apply.pass');
    return super.pass(v);
  }
}
class ABctrl_1__fn_apply = Bsctrl_1__fn_apply with Mxctrl_1__fn_apply;

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:183:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__fn_apply();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:192:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__dynamic_call': flow_alias_mixin_super_arg__dynamic_call, 'flow_alias_mixin_super_arg__dynamic_fn': flow_alias_mixin_super_arg__dynamic_fn, 'flow_alias_mixin_super_arg__fn_apply': flow_alias_mixin_super_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
