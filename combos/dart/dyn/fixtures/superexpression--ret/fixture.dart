import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__dynamic_call {
  int pass(int x) {
    p('fixture.dart:12:7 Upflow_super_method_arg__dynamic_call.pass');
    return x;
  }
}
class Downflow_super_method_arg__dynamic_call extends Upflow_super_method_arg__dynamic_call {
  @override
  int pass(int x) {
    p('fixture.dart:19:7 Downflow_super_method_arg__dynamic_call.pass');
    return super.pass(x);
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:26:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__dynamic_call();
    final r = o.pass(a);
    return r;
  }
}

Future<void> flow_super_method_arg__dynamic_call() async {
  p('fixture.dart:36:14 flow_super_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Upflow_super_method_arg__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:45:7 Upflow_super_method_arg__dynamic_fn.pass');
    return x;
  }
}
class Downflow_super_method_arg__dynamic_fn extends Upflow_super_method_arg__dynamic_fn {
  @override
  int pass(int x) {
    p('fixture.dart:52:7 Downflow_super_method_arg__dynamic_fn.pass');
    return super.pass(x);
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:58:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__dynamic_fn();
  final r = o.pass(a);
  return r;
}

Future<void> flow_super_method_arg__dynamic_fn() async {
  p('fixture.dart:67:14 flow_super_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Upflow_super_method_arg__fn_apply {
  int pass(int x) {
    p('fixture.dart:76:7 Upflow_super_method_arg__fn_apply.pass');
    return x;
  }
}
class Downflow_super_method_arg__fn_apply extends Upflow_super_method_arg__fn_apply {
  @override
  int pass(int x) {
    p('fixture.dart:83:7 Downflow_super_method_arg__fn_apply.pass');
    return super.pass(x);
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:89:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__fn_apply();
  final r = o.pass(a);
  return r;
}

Future<void> flow_super_method_arg__fn_apply() async {
  p('fixture.dart:98:14 flow_super_method_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Upctrl_1__dynamic_call {
  int pass(int x) {
    p('fixture.dart:106:7 Upctrl_1__dynamic_call.pass');
    return x;
  }
}
class Downctrl_1__dynamic_call extends Upctrl_1__dynamic_call {
  @override
  int pass(int x) {
    p('fixture.dart:113:7 Downctrl_1__dynamic_call.pass');
    return super.pass(x);
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:120:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__dynamic_call();
    final r = o.pass(a);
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

class Upctrl_1__dynamic_fn {
  int pass(int x) {
    p('fixture.dart:139:7 Upctrl_1__dynamic_fn.pass');
    return x;
  }
}
class Downctrl_1__dynamic_fn extends Upctrl_1__dynamic_fn {
  @override
  int pass(int x) {
    p('fixture.dart:146:7 Downctrl_1__dynamic_fn.pass');
    return super.pass(x);
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:152:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__dynamic_fn();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:161:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Upctrl_1__fn_apply {
  int pass(int x) {
    p('fixture.dart:170:7 Upctrl_1__fn_apply.pass');
    return x;
  }
}
class Downctrl_1__fn_apply extends Upctrl_1__fn_apply {
  @override
  int pass(int x) {
    p('fixture.dart:177:7 Downctrl_1__fn_apply.pass');
    return super.pass(x);
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:183:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__fn_apply();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:192:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__dynamic_call': flow_super_method_arg__dynamic_call, 'flow_super_method_arg__dynamic_fn': flow_super_method_arg__dynamic_fn, 'flow_super_method_arg__fn_apply': flow_super_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
