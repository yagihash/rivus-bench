import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Baseflow_super_arg_field__dynamic_call {
  final int a;
  final int b;
  Baseflow_super_arg_field__dynamic_call(this.a, this.b);
}

class Derivedflow_super_arg_field__dynamic_call extends Baseflow_super_arg_field__dynamic_call {
  Derivedflow_super_arg_field__dynamic_call(super.a, super.b);
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:22:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__dynamic_call(a, 0).a;
    return r;
  }
}

Future<void> flow_super_arg_field__dynamic_call() async {
  p('fixture.dart:31:14 flow_super_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Baseflow_super_arg_field__dynamic_fn {
  final int a;
  final int b;
  Baseflow_super_arg_field__dynamic_fn(this.a, this.b);
}

class Derivedflow_super_arg_field__dynamic_fn extends Baseflow_super_arg_field__dynamic_fn {
  Derivedflow_super_arg_field__dynamic_fn(super.a, super.b);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:49:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__dynamic_fn(a, 0).a;
  return r;
}

Future<void> flow_super_arg_field__dynamic_fn() async {
  p('fixture.dart:57:14 flow_super_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Baseflow_super_arg_field__fn_apply {
  final int a;
  final int b;
  Baseflow_super_arg_field__fn_apply(this.a, this.b);
}

class Derivedflow_super_arg_field__fn_apply extends Baseflow_super_arg_field__fn_apply {
  Derivedflow_super_arg_field__fn_apply(super.a, super.b);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__fn_apply(a, 0).a;
  return r;
}

Future<void> flow_super_arg_field__fn_apply() async {
  p('fixture.dart:83:14 flow_super_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Basectrl_1__dynamic_call {
  final int a;
  final int b;
  Basectrl_1__dynamic_call(this.a, this.b);
}

class Derivedctrl_1__dynamic_call extends Basectrl_1__dynamic_call {
  Derivedctrl_1__dynamic_call(super.a, super.b);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:101:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__dynamic_call(a, 0).a;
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

class Basectrl_1__dynamic_fn {
  final int a;
  final int b;
  Basectrl_1__dynamic_fn(this.a, this.b);
}

class Derivedctrl_1__dynamic_fn extends Basectrl_1__dynamic_fn {
  Derivedctrl_1__dynamic_fn(super.a, super.b);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:128:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__dynamic_fn(a, 0).a;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:136:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Basectrl_1__fn_apply {
  final int a;
  final int b;
  Basectrl_1__fn_apply(this.a, this.b);
}

class Derivedctrl_1__fn_apply extends Basectrl_1__fn_apply {
  Derivedctrl_1__fn_apply(super.a, super.b);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__fn_apply(a, 0).a;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:162:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field__dynamic_call': flow_super_arg_field__dynamic_call, 'flow_super_arg_field__dynamic_fn': flow_super_arg_field__dynamic_fn, 'flow_super_arg_field__fn_apply': flow_super_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
