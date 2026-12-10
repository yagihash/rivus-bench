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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:22:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__dynamic_call(a, 0).a;
    sink(r);
  }
}

Future<void> flow_super_arg_field__dynamic_call() async {
  p('fixture.dart:31:14 flow_super_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Baseflow_super_arg_field__dynamic_fn {
  final int a;
  final int b;
  Baseflow_super_arg_field__dynamic_fn(this.a, this.b);
}

class Derivedflow_super_arg_field__dynamic_fn extends Baseflow_super_arg_field__dynamic_fn {
  Derivedflow_super_arg_field__dynamic_fn(super.a, super.b);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__dynamic_fn(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__dynamic_fn() async {
  p('fixture.dart:56:14 flow_super_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Baseflow_super_arg_field__fn_apply {
  final int a;
  final int b;
  Baseflow_super_arg_field__fn_apply(this.a, this.b);
}

class Derivedflow_super_arg_field__fn_apply extends Baseflow_super_arg_field__fn_apply {
  Derivedflow_super_arg_field__fn_apply(super.a, super.b);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__fn_apply(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__fn_apply() async {
  p('fixture.dart:81:14 flow_super_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:98:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__dynamic_call(a, 0).a;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Basectrl_1__dynamic_fn {
  final int a;
  final int b;
  Basectrl_1__dynamic_fn(this.a, this.b);
}

class Derivedctrl_1__dynamic_fn extends Basectrl_1__dynamic_fn {
  Derivedctrl_1__dynamic_fn(super.a, super.b);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__dynamic_fn(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:132:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Basectrl_1__fn_apply {
  final int a;
  final int b;
  Basectrl_1__fn_apply(this.a, this.b);
}

class Derivedctrl_1__fn_apply extends Basectrl_1__fn_apply {
  Derivedctrl_1__fn_apply(super.a, super.b);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__fn_apply(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:157:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Baseflow_super_arg_field_string__dynamic_call {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__dynamic_call(this.a, this.b);
}

class Derivedflow_super_arg_field_string__dynamic_call extends Baseflow_super_arg_field_string__dynamic_call {
  Derivedflow_super_arg_field_string__dynamic_call(super.a, super.b);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:174:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Derivedflow_super_arg_field_string__dynamic_call(a, "").a;
    sinkString(r);
  }
}

Future<void> flow_super_arg_field_string__dynamic_call() async {
  p('fixture.dart:183:14 flow_super_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Baseflow_super_arg_field_string__dynamic_fn {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__dynamic_fn(this.a, this.b);
}

class Derivedflow_super_arg_field_string__dynamic_fn extends Baseflow_super_arg_field_string__dynamic_fn {
  Derivedflow_super_arg_field_string__dynamic_fn(super.a, super.b);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:200:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__dynamic_fn(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__dynamic_fn() async {
  p('fixture.dart:208:14 flow_super_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Baseflow_super_arg_field_string__fn_apply {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__fn_apply(this.a, this.b);
}

class Derivedflow_super_arg_field_string__fn_apply extends Baseflow_super_arg_field_string__fn_apply {
  Derivedflow_super_arg_field_string__fn_apply(super.a, super.b);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__fn_apply(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__fn_apply() async {
  p('fixture.dart:233:14 flow_super_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Basectrl_2__dynamic_call {
  final String a;
  final String b;
  Basectrl_2__dynamic_call(this.a, this.b);
}

class Derivedctrl_2__dynamic_call extends Basectrl_2__dynamic_call {
  Derivedctrl_2__dynamic_call(super.a, super.b);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:250:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Derivedctrl_2__dynamic_call(a, "").a;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:259:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Basectrl_2__dynamic_fn {
  final String a;
  final String b;
  Basectrl_2__dynamic_fn(this.a, this.b);
}

class Derivedctrl_2__dynamic_fn extends Basectrl_2__dynamic_fn {
  Derivedctrl_2__dynamic_fn(super.a, super.b);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__dynamic_fn(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:284:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Basectrl_2__fn_apply {
  final String a;
  final String b;
  Basectrl_2__fn_apply(this.a, this.b);
}

class Derivedctrl_2__fn_apply extends Basectrl_2__fn_apply {
  Derivedctrl_2__fn_apply(super.a, super.b);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:301:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__fn_apply(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:309:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field__dynamic_call': flow_super_arg_field__dynamic_call, 'flow_super_arg_field__dynamic_fn': flow_super_arg_field__dynamic_fn, 'flow_super_arg_field__fn_apply': flow_super_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_super_arg_field_string__dynamic_call': flow_super_arg_field_string__dynamic_call, 'flow_super_arg_field_string__dynamic_fn': flow_super_arg_field_string__dynamic_fn, 'flow_super_arg_field_string__fn_apply': flow_super_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
