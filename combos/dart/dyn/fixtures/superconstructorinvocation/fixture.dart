import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field__dynamic_call {
  final int a;

  Sbflow_super_call_arg_field__dynamic_call(this.a) {
    p('fixture.dart:14:3 Sbflow_super_call_arg_field__dynamic_call');
  }
}

class Sdflow_super_call_arg_field__dynamic_call extends Sbflow_super_call_arg_field__dynamic_call {
  Sdflow_super_call_arg_field__dynamic_call(int v)
      : super(v);
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:25:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__dynamic_call(a).a;
    sink(r);
  }
}

Future<void> flow_super_call_arg_field__dynamic_call() async {
  p('fixture.dart:34:14 flow_super_call_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Sbflow_super_call_arg_field__dynamic_fn {
  final int a;

  Sbflow_super_call_arg_field__dynamic_fn(this.a) {
    p('fixture.dart:44:3 Sbflow_super_call_arg_field__dynamic_fn');
  }
}

class Sdflow_super_call_arg_field__dynamic_fn extends Sbflow_super_call_arg_field__dynamic_fn {
  Sdflow_super_call_arg_field__dynamic_fn(int v)
      : super(v);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__dynamic_fn(a).a;
  sink(r);
}

Future<void> flow_super_call_arg_field__dynamic_fn() async {
  p('fixture.dart:62:14 flow_super_call_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Sbflow_super_call_arg_field__fn_apply {
  final int a;

  Sbflow_super_call_arg_field__fn_apply(this.a) {
    p('fixture.dart:72:3 Sbflow_super_call_arg_field__fn_apply');
  }
}

class Sdflow_super_call_arg_field__fn_apply extends Sbflow_super_call_arg_field__fn_apply {
  Sdflow_super_call_arg_field__fn_apply(int v)
      : super(v);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:82:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__fn_apply(a).a;
  sink(r);
}

Future<void> flow_super_call_arg_field__fn_apply() async {
  p('fixture.dart:90:14 flow_super_call_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Sbctrl_1__dynamic_call {
  final int a;

  Sbctrl_1__dynamic_call(this.a) {
    p('fixture.dart:99:3 Sbctrl_1__dynamic_call');
  }
}

class Sdctrl_1__dynamic_call extends Sbctrl_1__dynamic_call {
  Sdctrl_1__dynamic_call(int v)
      : super(v);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:110:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__dynamic_call(a).a;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:119:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Sbctrl_1__dynamic_fn {
  final int a;

  Sbctrl_1__dynamic_fn(this.a) {
    p('fixture.dart:129:3 Sbctrl_1__dynamic_fn');
  }
}

class Sdctrl_1__dynamic_fn extends Sbctrl_1__dynamic_fn {
  Sdctrl_1__dynamic_fn(int v)
      : super(v);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:139:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__dynamic_fn(a).a;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:147:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Sbctrl_1__fn_apply {
  final int a;

  Sbctrl_1__fn_apply(this.a) {
    p('fixture.dart:157:3 Sbctrl_1__fn_apply');
  }
}

class Sdctrl_1__fn_apply extends Sbctrl_1__fn_apply {
  Sdctrl_1__fn_apply(int v)
      : super(v);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:167:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__fn_apply(a).a;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:175:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Sbflow_super_call_arg_field_string__dynamic_call {
  final String a;

  Sbflow_super_call_arg_field_string__dynamic_call(this.a) {
    p('fixture.dart:184:3 Sbflow_super_call_arg_field_string__dynamic_call');
  }
}

class Sdflow_super_call_arg_field_string__dynamic_call extends Sbflow_super_call_arg_field_string__dynamic_call {
  Sdflow_super_call_arg_field_string__dynamic_call(String v)
      : super(v);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:195:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Sdflow_super_call_arg_field_string__dynamic_call(a).a;
    sinkString(r);
  }
}

Future<void> flow_super_call_arg_field_string__dynamic_call() async {
  p('fixture.dart:204:14 flow_super_call_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Sbflow_super_call_arg_field_string__dynamic_fn {
  final String a;

  Sbflow_super_call_arg_field_string__dynamic_fn(this.a) {
    p('fixture.dart:214:3 Sbflow_super_call_arg_field_string__dynamic_fn');
  }
}

class Sdflow_super_call_arg_field_string__dynamic_fn extends Sbflow_super_call_arg_field_string__dynamic_fn {
  Sdflow_super_call_arg_field_string__dynamic_fn(String v)
      : super(v);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:224:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__dynamic_fn(a).a;
  sinkString(r);
}

Future<void> flow_super_call_arg_field_string__dynamic_fn() async {
  p('fixture.dart:232:14 flow_super_call_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Sbflow_super_call_arg_field_string__fn_apply {
  final String a;

  Sbflow_super_call_arg_field_string__fn_apply(this.a) {
    p('fixture.dart:242:3 Sbflow_super_call_arg_field_string__fn_apply');
  }
}

class Sdflow_super_call_arg_field_string__fn_apply extends Sbflow_super_call_arg_field_string__fn_apply {
  Sdflow_super_call_arg_field_string__fn_apply(String v)
      : super(v);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:252:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__fn_apply(a).a;
  sinkString(r);
}

Future<void> flow_super_call_arg_field_string__fn_apply() async {
  p('fixture.dart:260:14 flow_super_call_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Sbctrl_2__dynamic_call {
  final String a;

  Sbctrl_2__dynamic_call(this.a) {
    p('fixture.dart:269:3 Sbctrl_2__dynamic_call');
  }
}

class Sdctrl_2__dynamic_call extends Sbctrl_2__dynamic_call {
  Sdctrl_2__dynamic_call(String v)
      : super(v);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:280:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Sdctrl_2__dynamic_call(a).a;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:289:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Sbctrl_2__dynamic_fn {
  final String a;

  Sbctrl_2__dynamic_fn(this.a) {
    p('fixture.dart:299:3 Sbctrl_2__dynamic_fn');
  }
}

class Sdctrl_2__dynamic_fn extends Sbctrl_2__dynamic_fn {
  Sdctrl_2__dynamic_fn(String v)
      : super(v);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:309:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__dynamic_fn(a).a;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:317:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Sbctrl_2__fn_apply {
  final String a;

  Sbctrl_2__fn_apply(this.a) {
    p('fixture.dart:327:3 Sbctrl_2__fn_apply');
  }
}

class Sdctrl_2__fn_apply extends Sbctrl_2__fn_apply {
  Sdctrl_2__fn_apply(String v)
      : super(v);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:337:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__fn_apply(a).a;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:345:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__dynamic_call': flow_super_call_arg_field__dynamic_call, 'flow_super_call_arg_field__dynamic_fn': flow_super_call_arg_field__dynamic_fn, 'flow_super_call_arg_field__fn_apply': flow_super_call_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_super_call_arg_field_string__dynamic_call': flow_super_call_arg_field_string__dynamic_call, 'flow_super_call_arg_field_string__dynamic_fn': flow_super_call_arg_field_string__dynamic_fn, 'flow_super_call_arg_field_string__fn_apply': flow_super_call_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
