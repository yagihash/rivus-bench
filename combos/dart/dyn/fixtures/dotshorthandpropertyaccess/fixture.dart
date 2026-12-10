import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_field__dynamic_call {
  final int n;
  Dshflow_static_field__dynamic_call(this.n);
  static Dshflow_static_field__dynamic_call last = Dshflow_static_field__dynamic_call(0);
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:18:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__dynamic_call.last = Dshflow_static_field__dynamic_call(a);
    final Dshflow_static_field__dynamic_call b = .last;
    sink(b.n);
  }
}

Future<void> flow_static_field__dynamic_call() async {
  p('fixture.dart:28:14 flow_static_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Dshflow_static_field__dynamic_fn {
  final int n;
  Dshflow_static_field__dynamic_fn(this.n);
  static Dshflow_static_field__dynamic_fn last = Dshflow_static_field__dynamic_fn(0);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:41:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__dynamic_fn.last = Dshflow_static_field__dynamic_fn(a);
  final Dshflow_static_field__dynamic_fn b = .last;
  sink(b.n);
}

Future<void> flow_static_field__dynamic_fn() async {
  p('fixture.dart:50:14 flow_static_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Dshflow_static_field__fn_apply {
  final int n;
  Dshflow_static_field__fn_apply(this.n);
  static Dshflow_static_field__fn_apply last = Dshflow_static_field__fn_apply(0);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__fn_apply.last = Dshflow_static_field__fn_apply(a);
  final Dshflow_static_field__fn_apply b = .last;
  sink(b.n);
}

Future<void> flow_static_field__fn_apply() async {
  p('fixture.dart:72:14 flow_static_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Dshctrl_1__dynamic_call {
  final int n;
  Dshctrl_1__dynamic_call(this.n);
  static Dshctrl_1__dynamic_call last = Dshctrl_1__dynamic_call(0);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:85:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__dynamic_call.last = Dshctrl_1__dynamic_call(a);
    final Dshctrl_1__dynamic_call b = .last;
    sink(b.n);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:95:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Dshctrl_1__dynamic_fn {
  final int n;
  Dshctrl_1__dynamic_fn(this.n);
  static Dshctrl_1__dynamic_fn last = Dshctrl_1__dynamic_fn(0);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:108:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__dynamic_fn.last = Dshctrl_1__dynamic_fn(a);
  final Dshctrl_1__dynamic_fn b = .last;
  sink(b.n);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:117:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Dshctrl_1__fn_apply {
  final int n;
  Dshctrl_1__fn_apply(this.n);
  static Dshctrl_1__fn_apply last = Dshctrl_1__fn_apply(0);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__fn_apply.last = Dshctrl_1__fn_apply(a);
  final Dshctrl_1__fn_apply b = .last;
  sink(b.n);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:139:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Dshflow_static_field_string__dynamic_call {
  final String n;
  Dshflow_static_field_string__dynamic_call(this.n);
  static Dshflow_static_field_string__dynamic_call last = Dshflow_static_field_string__dynamic_call("");
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:152:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    Dshflow_static_field_string__dynamic_call.last = Dshflow_static_field_string__dynamic_call(a);
    final Dshflow_static_field_string__dynamic_call b = .last;
    sinkString(b.n);
  }
}

Future<void> flow_static_field_string__dynamic_call() async {
  p('fixture.dart:162:14 flow_static_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Dshflow_static_field_string__dynamic_fn {
  final String n;
  Dshflow_static_field_string__dynamic_fn(this.n);
  static Dshflow_static_field_string__dynamic_fn last = Dshflow_static_field_string__dynamic_fn("");
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:175:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__dynamic_fn.last = Dshflow_static_field_string__dynamic_fn(a);
  final Dshflow_static_field_string__dynamic_fn b = .last;
  sinkString(b.n);
}

Future<void> flow_static_field_string__dynamic_fn() async {
  p('fixture.dart:184:14 flow_static_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Dshflow_static_field_string__fn_apply {
  final String n;
  Dshflow_static_field_string__fn_apply(this.n);
  static Dshflow_static_field_string__fn_apply last = Dshflow_static_field_string__fn_apply("");
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:197:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__fn_apply.last = Dshflow_static_field_string__fn_apply(a);
  final Dshflow_static_field_string__fn_apply b = .last;
  sinkString(b.n);
}

Future<void> flow_static_field_string__fn_apply() async {
  p('fixture.dart:206:14 flow_static_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Dshctrl_2__dynamic_call {
  final String n;
  Dshctrl_2__dynamic_call(this.n);
  static Dshctrl_2__dynamic_call last = Dshctrl_2__dynamic_call("");
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:219:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    Dshctrl_2__dynamic_call.last = Dshctrl_2__dynamic_call(a);
    final Dshctrl_2__dynamic_call b = .last;
    sinkString(b.n);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Dshctrl_2__dynamic_fn {
  final String n;
  Dshctrl_2__dynamic_fn(this.n);
  static Dshctrl_2__dynamic_fn last = Dshctrl_2__dynamic_fn("");
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:242:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__dynamic_fn.last = Dshctrl_2__dynamic_fn(a);
  final Dshctrl_2__dynamic_fn b = .last;
  sinkString(b.n);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:251:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Dshctrl_2__fn_apply {
  final String n;
  Dshctrl_2__fn_apply(this.n);
  static Dshctrl_2__fn_apply last = Dshctrl_2__fn_apply("");
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:264:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__fn_apply.last = Dshctrl_2__fn_apply(a);
  final Dshctrl_2__fn_apply b = .last;
  sinkString(b.n);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:273:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__dynamic_call': flow_static_field__dynamic_call, 'flow_static_field__dynamic_fn': flow_static_field__dynamic_fn, 'flow_static_field__fn_apply': flow_static_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_static_field_string__dynamic_call': flow_static_field_string__dynamic_call, 'flow_static_field_string__dynamic_fn': flow_static_field_string__dynamic_fn, 'flow_static_field_string__fn_apply': flow_static_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
