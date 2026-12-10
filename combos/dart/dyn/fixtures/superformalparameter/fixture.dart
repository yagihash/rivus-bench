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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:24:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__dynamic_call(a).a;
    sink(r);
  }
}

Future<void> flow_superformal_arg_field__dynamic_call() async {
  p('fixture.dart:33:14 flow_superformal_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Spflow_superformal_arg_field__dynamic_fn {
  final int a;

  Spflow_superformal_arg_field__dynamic_fn(this.a) {
    p('fixture.dart:43:3 Spflow_superformal_arg_field__dynamic_fn');
  }
}

class Sqflow_superformal_arg_field__dynamic_fn extends Spflow_superformal_arg_field__dynamic_fn {
  Sqflow_superformal_arg_field__dynamic_fn(super.a);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:52:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__dynamic_fn(a).a;
  sink(r);
}

Future<void> flow_superformal_arg_field__dynamic_fn() async {
  p('fixture.dart:60:14 flow_superformal_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Spflow_superformal_arg_field__fn_apply {
  final int a;

  Spflow_superformal_arg_field__fn_apply(this.a) {
    p('fixture.dart:70:3 Spflow_superformal_arg_field__fn_apply');
  }
}

class Sqflow_superformal_arg_field__fn_apply extends Spflow_superformal_arg_field__fn_apply {
  Sqflow_superformal_arg_field__fn_apply(super.a);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:79:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__fn_apply(a).a;
  sink(r);
}

Future<void> flow_superformal_arg_field__fn_apply() async {
  p('fixture.dart:87:14 flow_superformal_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Spctrl_1__dynamic_call {
  final int a;

  Spctrl_1__dynamic_call(this.a) {
    p('fixture.dart:96:3 Spctrl_1__dynamic_call');
  }
}

class Sqctrl_1__dynamic_call extends Spctrl_1__dynamic_call {
  Sqctrl_1__dynamic_call(super.a);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:106:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__dynamic_call(a).a;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:115:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Spctrl_1__dynamic_fn {
  final int a;

  Spctrl_1__dynamic_fn(this.a) {
    p('fixture.dart:125:3 Spctrl_1__dynamic_fn');
  }
}

class Sqctrl_1__dynamic_fn extends Spctrl_1__dynamic_fn {
  Sqctrl_1__dynamic_fn(super.a);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:134:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__dynamic_fn(a).a;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:142:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Spctrl_1__fn_apply {
  final int a;

  Spctrl_1__fn_apply(this.a) {
    p('fixture.dart:152:3 Spctrl_1__fn_apply');
  }
}

class Sqctrl_1__fn_apply extends Spctrl_1__fn_apply {
  Sqctrl_1__fn_apply(super.a);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:161:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__fn_apply(a).a;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:169:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Spflow_superformal_arg_field_string__dynamic_call {
  final String a;

  Spflow_superformal_arg_field_string__dynamic_call(this.a) {
    p('fixture.dart:178:3 Spflow_superformal_arg_field_string__dynamic_call');
  }
}

class Sqflow_superformal_arg_field_string__dynamic_call extends Spflow_superformal_arg_field_string__dynamic_call {
  Sqflow_superformal_arg_field_string__dynamic_call(super.a);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:188:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Sqflow_superformal_arg_field_string__dynamic_call(a).a;
    sinkString(r);
  }
}

Future<void> flow_superformal_arg_field_string__dynamic_call() async {
  p('fixture.dart:197:14 flow_superformal_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Spflow_superformal_arg_field_string__dynamic_fn {
  final String a;

  Spflow_superformal_arg_field_string__dynamic_fn(this.a) {
    p('fixture.dart:207:3 Spflow_superformal_arg_field_string__dynamic_fn');
  }
}

class Sqflow_superformal_arg_field_string__dynamic_fn extends Spflow_superformal_arg_field_string__dynamic_fn {
  Sqflow_superformal_arg_field_string__dynamic_fn(super.a);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:216:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__dynamic_fn(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__dynamic_fn() async {
  p('fixture.dart:224:14 flow_superformal_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Spflow_superformal_arg_field_string__fn_apply {
  final String a;

  Spflow_superformal_arg_field_string__fn_apply(this.a) {
    p('fixture.dart:234:3 Spflow_superformal_arg_field_string__fn_apply');
  }
}

class Sqflow_superformal_arg_field_string__fn_apply extends Spflow_superformal_arg_field_string__fn_apply {
  Sqflow_superformal_arg_field_string__fn_apply(super.a);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:243:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__fn_apply(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__fn_apply() async {
  p('fixture.dart:251:14 flow_superformal_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Spctrl_2__dynamic_call {
  final String a;

  Spctrl_2__dynamic_call(this.a) {
    p('fixture.dart:260:3 Spctrl_2__dynamic_call');
  }
}

class Sqctrl_2__dynamic_call extends Spctrl_2__dynamic_call {
  Sqctrl_2__dynamic_call(super.a);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:270:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Sqctrl_2__dynamic_call(a).a;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:279:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Spctrl_2__dynamic_fn {
  final String a;

  Spctrl_2__dynamic_fn(this.a) {
    p('fixture.dart:289:3 Spctrl_2__dynamic_fn');
  }
}

class Sqctrl_2__dynamic_fn extends Spctrl_2__dynamic_fn {
  Sqctrl_2__dynamic_fn(super.a);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:298:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__dynamic_fn(a).a;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:306:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Spctrl_2__fn_apply {
  final String a;

  Spctrl_2__fn_apply(this.a) {
    p('fixture.dart:316:3 Spctrl_2__fn_apply');
  }
}

class Sqctrl_2__fn_apply extends Spctrl_2__fn_apply {
  Sqctrl_2__fn_apply(super.a);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:325:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__fn_apply(a).a;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:333:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__dynamic_call': flow_superformal_arg_field__dynamic_call, 'flow_superformal_arg_field__dynamic_fn': flow_superformal_arg_field__dynamic_fn, 'flow_superformal_arg_field__fn_apply': flow_superformal_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_superformal_arg_field_string__dynamic_call': flow_superformal_arg_field_string__dynamic_call, 'flow_superformal_arg_field_string__dynamic_fn': flow_superformal_arg_field_string__dynamic_fn, 'flow_superformal_arg_field_string__fn_apply': flow_superformal_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
