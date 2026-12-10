import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Shapeflow_factory_arg_field__dynamic_call {
  final int n;
  Shapeflow_factory_arg_field__dynamic_call._(this.n);

  factory Shapeflow_factory_arg_field__dynamic_call(int n) {
    p('fixture.dart:15:11 Shapeflow_factory_arg_field__dynamic_call');
    return Shapeflow_factory_arg_field__dynamic_call._(n);
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:22:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__dynamic_call(a).n;
    sink(r);
  }
}

Future<void> flow_factory_arg_field__dynamic_call() async {
  p('fixture.dart:31:14 flow_factory_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Shapeflow_factory_arg_field__dynamic_fn {
  final int n;
  Shapeflow_factory_arg_field__dynamic_fn._(this.n);

  factory Shapeflow_factory_arg_field__dynamic_fn(int n) {
    p('fixture.dart:42:11 Shapeflow_factory_arg_field__dynamic_fn');
    return Shapeflow_factory_arg_field__dynamic_fn._(n);
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__dynamic_fn(a).n;
  sink(r);
}

Future<void> flow_factory_arg_field__dynamic_fn() async {
  p('fixture.dart:56:14 flow_factory_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Shapeflow_factory_arg_field__fn_apply {
  final int n;
  Shapeflow_factory_arg_field__fn_apply._(this.n);

  factory Shapeflow_factory_arg_field__fn_apply(int n) {
    p('fixture.dart:67:11 Shapeflow_factory_arg_field__fn_apply');
    return Shapeflow_factory_arg_field__fn_apply._(n);
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__fn_apply(a).n;
  sink(r);
}

Future<void> flow_factory_arg_field__fn_apply() async {
  p('fixture.dart:81:14 flow_factory_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Shapectrl_1__dynamic_call {
  final int n;
  Shapectrl_1__dynamic_call._(this.n);

  factory Shapectrl_1__dynamic_call(int n) {
    p('fixture.dart:91:11 Shapectrl_1__dynamic_call');
    return Shapectrl_1__dynamic_call._(n);
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:98:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__dynamic_call(a).n;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Shapectrl_1__dynamic_fn {
  final int n;
  Shapectrl_1__dynamic_fn._(this.n);

  factory Shapectrl_1__dynamic_fn(int n) {
    p('fixture.dart:118:11 Shapectrl_1__dynamic_fn');
    return Shapectrl_1__dynamic_fn._(n);
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__dynamic_fn(a).n;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:132:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Shapectrl_1__fn_apply {
  final int n;
  Shapectrl_1__fn_apply._(this.n);

  factory Shapectrl_1__fn_apply(int n) {
    p('fixture.dart:143:11 Shapectrl_1__fn_apply');
    return Shapectrl_1__fn_apply._(n);
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__fn_apply(a).n;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:157:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Shapeflow_factory_arg_field_string__dynamic_call {
  final String n;
  Shapeflow_factory_arg_field_string__dynamic_call._(this.n);

  factory Shapeflow_factory_arg_field_string__dynamic_call(String n) {
    p('fixture.dart:167:11 Shapeflow_factory_arg_field_string__dynamic_call');
    return Shapeflow_factory_arg_field_string__dynamic_call._(n);
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:174:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Shapeflow_factory_arg_field_string__dynamic_call(a).n;
    sinkString(r);
  }
}

Future<void> flow_factory_arg_field_string__dynamic_call() async {
  p('fixture.dart:183:14 flow_factory_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Shapeflow_factory_arg_field_string__dynamic_fn {
  final String n;
  Shapeflow_factory_arg_field_string__dynamic_fn._(this.n);

  factory Shapeflow_factory_arg_field_string__dynamic_fn(String n) {
    p('fixture.dart:194:11 Shapeflow_factory_arg_field_string__dynamic_fn');
    return Shapeflow_factory_arg_field_string__dynamic_fn._(n);
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:200:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__dynamic_fn(a).n;
  sinkString(r);
}

Future<void> flow_factory_arg_field_string__dynamic_fn() async {
  p('fixture.dart:208:14 flow_factory_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Shapeflow_factory_arg_field_string__fn_apply {
  final String n;
  Shapeflow_factory_arg_field_string__fn_apply._(this.n);

  factory Shapeflow_factory_arg_field_string__fn_apply(String n) {
    p('fixture.dart:219:11 Shapeflow_factory_arg_field_string__fn_apply');
    return Shapeflow_factory_arg_field_string__fn_apply._(n);
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__fn_apply(a).n;
  sinkString(r);
}

Future<void> flow_factory_arg_field_string__fn_apply() async {
  p('fixture.dart:233:14 flow_factory_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Shapectrl_2__dynamic_call {
  final String n;
  Shapectrl_2__dynamic_call._(this.n);

  factory Shapectrl_2__dynamic_call(String n) {
    p('fixture.dart:243:11 Shapectrl_2__dynamic_call');
    return Shapectrl_2__dynamic_call._(n);
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:250:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Shapectrl_2__dynamic_call(a).n;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:259:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Shapectrl_2__dynamic_fn {
  final String n;
  Shapectrl_2__dynamic_fn._(this.n);

  factory Shapectrl_2__dynamic_fn(String n) {
    p('fixture.dart:270:11 Shapectrl_2__dynamic_fn');
    return Shapectrl_2__dynamic_fn._(n);
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__dynamic_fn(a).n;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:284:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Shapectrl_2__fn_apply {
  final String n;
  Shapectrl_2__fn_apply._(this.n);

  factory Shapectrl_2__fn_apply(String n) {
    p('fixture.dart:295:11 Shapectrl_2__fn_apply');
    return Shapectrl_2__fn_apply._(n);
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:301:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__fn_apply(a).n;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:309:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field__dynamic_call': flow_factory_arg_field__dynamic_call, 'flow_factory_arg_field__dynamic_fn': flow_factory_arg_field__dynamic_fn, 'flow_factory_arg_field__fn_apply': flow_factory_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_factory_arg_field_string__dynamic_call': flow_factory_arg_field_string__dynamic_call, 'flow_factory_arg_field_string__dynamic_fn': flow_factory_arg_field_string__dynamic_fn, 'flow_factory_arg_field_string__fn_apply': flow_factory_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
