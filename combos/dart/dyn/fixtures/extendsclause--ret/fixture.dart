import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field__dynamic_call {
  int s = 0;
  int take() {
    p('fixture.dart:13:7 Upflow_extends_inherited_field__dynamic_call.take');
    return s;
  }
}
class Downflow_extends_inherited_field__dynamic_call extends Upflow_extends_inherited_field__dynamic_call {}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:21:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__dynamic_call();
    o.s = a;
    final r = o.take();
    return r;
  }
}

Future<void> flow_extends_inherited_field__dynamic_call() async {
  p('fixture.dart:32:14 flow_extends_inherited_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Upflow_extends_inherited_field__dynamic_fn {
  int s = 0;
  int take() {
    p('fixture.dart:42:7 Upflow_extends_inherited_field__dynamic_fn.take');
    return s;
  }
}
class Downflow_extends_inherited_field__dynamic_fn extends Upflow_extends_inherited_field__dynamic_fn {}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:49:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__dynamic_fn();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_extends_inherited_field__dynamic_fn() async {
  p('fixture.dart:59:14 flow_extends_inherited_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Upflow_extends_inherited_field__fn_apply {
  int s = 0;
  int take() {
    p('fixture.dart:69:7 Upflow_extends_inherited_field__fn_apply.take');
    return s;
  }
}
class Downflow_extends_inherited_field__fn_apply extends Upflow_extends_inherited_field__fn_apply {}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:76:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__fn_apply();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_extends_inherited_field__fn_apply() async {
  p('fixture.dart:86:14 flow_extends_inherited_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Upctrl_1__dynamic_call {
  int s = 0;
  int take() {
    p('fixture.dart:95:7 Upctrl_1__dynamic_call.take');
    return s;
  }
}
class Downctrl_1__dynamic_call extends Upctrl_1__dynamic_call {}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:103:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__dynamic_call();
    o.s = a;
    final r = o.take();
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

class Upctrl_1__dynamic_fn {
  int s = 0;
  int take() {
    p('fixture.dart:124:7 Upctrl_1__dynamic_fn.take');
    return s;
  }
}
class Downctrl_1__dynamic_fn extends Upctrl_1__dynamic_fn {}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:131:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__dynamic_fn();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Upctrl_1__fn_apply {
  int s = 0;
  int take() {
    p('fixture.dart:151:7 Upctrl_1__fn_apply.take');
    return s;
  }
}
class Downctrl_1__fn_apply extends Upctrl_1__fn_apply {}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:158:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__fn_apply();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:168:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__dynamic_call': flow_extends_inherited_field__dynamic_call, 'flow_extends_inherited_field__dynamic_fn': flow_extends_inherited_field__dynamic_fn, 'flow_extends_inherited_field__fn_apply': flow_extends_inherited_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
