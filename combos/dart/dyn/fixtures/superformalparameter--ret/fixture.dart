import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Spflow_superformal_arg_field__dynamic_call {
  final int a;

  Spflow_superformal_arg_field__dynamic_call(this.a) {
    p('fixture.dart:14:3 Spflow_superformal_arg_field__dynamic_call');
  }
}

class Sqflow_superformal_arg_field__dynamic_call extends Spflow_superformal_arg_field__dynamic_call {
  Sqflow_superformal_arg_field__dynamic_call(super.a);
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:24:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__dynamic_call(a).a;
    return r;
  }
}

Future<void> flow_superformal_arg_field__dynamic_call() async {
  p('fixture.dart:33:14 flow_superformal_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Spflow_superformal_arg_field__dynamic_fn {
  final int a;

  Spflow_superformal_arg_field__dynamic_fn(this.a) {
    p('fixture.dart:44:3 Spflow_superformal_arg_field__dynamic_fn');
  }
}

class Sqflow_superformal_arg_field__dynamic_fn extends Spflow_superformal_arg_field__dynamic_fn {
  Sqflow_superformal_arg_field__dynamic_fn(super.a);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:53:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__dynamic_fn(a).a;
  return r;
}

Future<void> flow_superformal_arg_field__dynamic_fn() async {
  p('fixture.dart:61:14 flow_superformal_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Spflow_superformal_arg_field__fn_apply {
  final int a;

  Spflow_superformal_arg_field__fn_apply(this.a) {
    p('fixture.dart:72:3 Spflow_superformal_arg_field__fn_apply');
  }
}

class Sqflow_superformal_arg_field__fn_apply extends Spflow_superformal_arg_field__fn_apply {
  Sqflow_superformal_arg_field__fn_apply(super.a);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:81:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__fn_apply(a).a;
  return r;
}

Future<void> flow_superformal_arg_field__fn_apply() async {
  p('fixture.dart:89:14 flow_superformal_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Spctrl_1__dynamic_call {
  final int a;

  Spctrl_1__dynamic_call(this.a) {
    p('fixture.dart:99:3 Spctrl_1__dynamic_call');
  }
}

class Sqctrl_1__dynamic_call extends Spctrl_1__dynamic_call {
  Sqctrl_1__dynamic_call(super.a);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:109:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__dynamic_call(a).a;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:118:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Spctrl_1__dynamic_fn {
  final int a;

  Spctrl_1__dynamic_fn(this.a) {
    p('fixture.dart:129:3 Spctrl_1__dynamic_fn');
  }
}

class Sqctrl_1__dynamic_fn extends Spctrl_1__dynamic_fn {
  Sqctrl_1__dynamic_fn(super.a);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:138:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__dynamic_fn(a).a;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:146:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Spctrl_1__fn_apply {
  final int a;

  Spctrl_1__fn_apply(this.a) {
    p('fixture.dart:157:3 Spctrl_1__fn_apply');
  }
}

class Sqctrl_1__fn_apply extends Spctrl_1__fn_apply {
  Sqctrl_1__fn_apply(super.a);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:166:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__fn_apply(a).a;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:174:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__dynamic_call': flow_superformal_arg_field__dynamic_call, 'flow_superformal_arg_field__dynamic_fn': flow_superformal_arg_field__dynamic_fn, 'flow_superformal_arg_field__fn_apply': flow_superformal_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
