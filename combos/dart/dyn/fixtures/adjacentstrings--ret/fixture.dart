import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:12:15 CtxDynI.m');
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    return r;
  }
}

Future<void> flow_joined__dynamic_call() async {
  p('fixture.dart:23:14 flow_joined__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:31:13 ctxDynFnI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}

Future<void> flow_joined__dynamic_fn() async {
  p('fixture.dart:41:14 flow_joined__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:49:13 ctxApplyI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}

Future<void> flow_joined__fn_apply() async {
  p('fixture.dart:59:14 flow_joined__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:67:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:78:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:86:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:96:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:104:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:114:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined__dynamic_call': flow_joined__dynamic_call, 'flow_joined__dynamic_fn': flow_joined__dynamic_fn, 'flow_joined__fn_apply': flow_joined__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
