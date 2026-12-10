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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:22:15 CtxDynI.m');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__dynamic_call(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

Future<void> flow_to_string__dynamic_call() async {
  p('fixture.dart:34:14 flow_to_string__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Tagflow_to_string__dynamic_fn {
  final int n;
  Tagflow_to_string__dynamic_fn(this.n);
  @override
  String toString() {
    p('fixture.dart:46:10 Tagflow_to_string__dynamic_fn.toString');
    return 'tag$n';
  }
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:52:13 ctxDynFnI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__dynamic_fn(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> flow_to_string__dynamic_fn() async {
  p('fixture.dart:63:14 flow_to_string__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Tagflow_to_string__fn_apply {
  final int n;
  Tagflow_to_string__fn_apply(this.n);
  @override
  String toString() {
    p('fixture.dart:75:10 Tagflow_to_string__fn_apply.toString');
    return 'tag$n';
  }
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:81:13 ctxApplyI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__fn_apply(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> flow_to_string__fn_apply() async {
  p('fixture.dart:92:14 flow_to_string__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class Tagctrl_1__dynamic_call {
  final int n;
  Tagctrl_1__dynamic_call(this.n);
  @override
  String toString() {
    p('fixture.dart:103:10 Tagctrl_1__dynamic_call.toString');
    return 'tag$n';
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:110:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__dynamic_call(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Tagctrl_1__dynamic_fn {
  final int n;
  Tagctrl_1__dynamic_fn(this.n);
  @override
  String toString() {
    p('fixture.dart:134:10 Tagctrl_1__dynamic_fn.toString');
    return 'tag$n';
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:140:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__dynamic_fn(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:151:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Tagctrl_1__fn_apply {
  final int n;
  Tagctrl_1__fn_apply(this.n);
  @override
  String toString() {
    p('fixture.dart:163:10 Tagctrl_1__fn_apply.toString');
    return 'tag$n';
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:169:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__fn_apply(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:180:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__dynamic_call': flow_to_string__dynamic_call, 'flow_to_string__dynamic_fn': flow_to_string__dynamic_fn, 'flow_to_string__fn_apply': flow_to_string__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
