import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Tagflow_to_string__dynamic_call {
  final int n;
  Tagflow_to_string__dynamic_call(this.n);
  @override
  String toString() {
    p('fixture.dart:15:10 Tagflow_to_string__dynamic_call.toString');
    return 'tag$n';
  }
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:22:16 CtxDynI.m');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__dynamic_call(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

Future<void> flow_to_string__dynamic_call() async {
  p('fixture.dart:34:14 flow_to_string__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

class Tagflow_to_string__dynamic_fn {
  final int n;
  Tagflow_to_string__dynamic_fn(this.n);
  @override
  String toString() {
    p('fixture.dart:45:10 Tagflow_to_string__dynamic_fn.toString');
    return 'tag$n';
  }
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:51:14 ctxDynFnI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__dynamic_fn(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> flow_to_string__dynamic_fn() async {
  p('fixture.dart:62:14 flow_to_string__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

class Tagflow_to_string__fn_apply {
  final int n;
  Tagflow_to_string__fn_apply(this.n);
  @override
  String toString() {
    p('fixture.dart:73:10 Tagflow_to_string__fn_apply.toString');
    return 'tag$n';
  }
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:79:14 ctxApplyI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__fn_apply(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> flow_to_string__fn_apply() async {
  p('fixture.dart:90:14 flow_to_string__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class Tagctrl_1__dynamic_call {
  final int n;
  Tagctrl_1__dynamic_call(this.n);
  @override
  String toString() {
    p('fixture.dart:100:10 Tagctrl_1__dynamic_call.toString');
    return 'tag$n';
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:107:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__dynamic_call(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:119:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Tagctrl_1__dynamic_fn {
  final int n;
  Tagctrl_1__dynamic_fn(this.n);
  @override
  String toString() {
    p('fixture.dart:130:10 Tagctrl_1__dynamic_fn.toString');
    return 'tag$n';
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:136:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__dynamic_fn(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:147:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Tagctrl_1__fn_apply {
  final int n;
  Tagctrl_1__fn_apply(this.n);
  @override
  String toString() {
    p('fixture.dart:158:10 Tagctrl_1__fn_apply.toString');
    return 'tag$n';
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:164:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__fn_apply(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:175:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Tagflow_to_string_string__dynamic_call {
  final String n;
  Tagflow_to_string_string__dynamic_call(this.n);
  @override
  String toString() {
    p('fixture.dart:185:10 Tagflow_to_string_string__dynamic_call.toString');
    return 'tag$n';
  }
}

class CtxDynSI {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:192:16 CtxDynSI.m');
    final a = ctxSrc;
    final u = "c20";
    final o = Tagflow_to_string_string__dynamic_call(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

Future<void> flow_to_string_string__dynamic_call() async {
  p('fixture.dart:204:14 flow_to_string_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSI();
  await ctxD.m(ctxS);
}

class Tagflow_to_string_string__dynamic_fn {
  final String n;
  Tagflow_to_string_string__dynamic_fn(this.n);
  @override
  String toString() {
    p('fixture.dart:215:10 Tagflow_to_string_string__dynamic_fn.toString');
    return 'tag$n';
  }
}

Future<void> ctxDynFnSI(String ctxSrc) async {
  p('fixture.dart:221:14 ctxDynFnSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__dynamic_fn(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__dynamic_fn() async {
  p('fixture.dart:232:14 flow_to_string_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSI;
  await ctxF(ctxS);
}

class Tagflow_to_string_string__fn_apply {
  final String n;
  Tagflow_to_string_string__fn_apply(this.n);
  @override
  String toString() {
    p('fixture.dart:243:10 Tagflow_to_string_string__fn_apply.toString');
    return 'tag$n';
  }
}

Future<void> ctxApplySI(String ctxSrc) async {
  p('fixture.dart:249:14 ctxApplySI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__fn_apply(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__fn_apply() async {
  p('fixture.dart:260:14 flow_to_string_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySI, [ctxS]);
}

class Tagctrl_2__dynamic_call {
  final String n;
  Tagctrl_2__dynamic_call(this.n);
  @override
  String toString() {
    p('fixture.dart:270:10 Tagctrl_2__dynamic_call.toString');
    return 'tag$n';
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:277:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final o = Tagctrl_2__dynamic_call(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:289:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Tagctrl_2__dynamic_fn {
  final String n;
  Tagctrl_2__dynamic_fn(this.n);
  @override
  String toString() {
    p('fixture.dart:300:10 Tagctrl_2__dynamic_fn.toString');
    return 'tag$n';
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:306:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__dynamic_fn(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:317:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Tagctrl_2__fn_apply {
  final String n;
  Tagctrl_2__fn_apply(this.n);
  @override
  String toString() {
    p('fixture.dart:328:10 Tagctrl_2__fn_apply.toString');
    return 'tag$n';
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:334:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__fn_apply(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:345:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__dynamic_call': flow_to_string__dynamic_call, 'flow_to_string__dynamic_fn': flow_to_string__dynamic_fn, 'flow_to_string__fn_apply': flow_to_string__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_to_string_string__dynamic_call': flow_to_string_string__dynamic_call, 'flow_to_string_string__dynamic_fn': flow_to_string_string__dynamic_fn, 'flow_to_string_string__fn_apply': flow_to_string_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
