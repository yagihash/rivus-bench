import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:12:15 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:17:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

Future<void> flow_localfn_capture__dynamic_call() async {
  p('fixture.dart:26:14 flow_localfn_capture__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:34:13 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:39:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> flow_localfn_capture__dynamic_fn() async {
  p('fixture.dart:47:14 flow_localfn_capture__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:60:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> flow_localfn_capture__fn_apply() async {
  p('fixture.dart:68:14 flow_localfn_capture__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:76:15 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:81:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:90:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:98:13 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:103:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:119:13 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:124:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:132:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__dynamic_call': flow_localfn_capture__dynamic_call, 'flow_localfn_capture__dynamic_fn': flow_localfn_capture__dynamic_fn, 'flow_localfn_capture__fn_apply': flow_localfn_capture__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
