import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

T sameg<T>(T v) {
  p('fixture.dart:11:3 sameg');
  return v;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    return r;
  }
}

Future<void> flow_ref_call__dynamic_call() async {
  p('fixture.dart:27:14 flow_ref_call__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:35:13 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

Future<void> flow_ref_call__dynamic_fn() async {
  p('fixture.dart:44:14 flow_ref_call__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:52:13 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

Future<void> flow_ref_call__fn_apply() async {
  p('fixture.dart:61:14 flow_ref_call__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:69:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:79:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:87:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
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
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:113:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ref_call__dynamic_call': flow_ref_call__dynamic_call, 'flow_ref_call__dynamic_fn': flow_ref_call__dynamic_fn, 'flow_ref_call__fn_apply': flow_ref_call__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
