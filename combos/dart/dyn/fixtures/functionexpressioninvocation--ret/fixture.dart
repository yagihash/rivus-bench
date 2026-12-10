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
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:17:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:21:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

Future<void> flow_invoke_arg__dynamic_call() async {
  p('fixture.dart:31:14 flow_invoke_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:13 ctxDynFnE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:44:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:48:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_invoke_arg__dynamic_fn() async {
  p('fixture.dart:57:14 flow_invoke_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:65:13 ctxApplyE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:70:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:74:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_invoke_arg__fn_apply() async {
  p('fixture.dart:83:14 flow_invoke_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:91:15 CtxDynI.m');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:96:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:100:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

Future<void> flow_callee_choice__dynamic_call() async {
  p('fixture.dart:110:14 flow_callee_choice__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:118:13 ctxDynFnI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:123:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:127:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_callee_choice__dynamic_fn() async {
  p('fixture.dart:136:14 flow_callee_choice__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:144:13 ctxApplyI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:149:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:153:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_callee_choice__fn_apply() async {
  p('fixture.dart:162:14 flow_callee_choice__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:170:15 CtxDynC.m');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:175:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:179:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:189:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:197:13 ctxDynFnC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:202:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:206:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:215:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:223:13 ctxApplyC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:228:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:232:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:241:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__dynamic_call': flow_invoke_arg__dynamic_call, 'flow_invoke_arg__dynamic_fn': flow_invoke_arg__dynamic_fn, 'flow_invoke_arg__fn_apply': flow_invoke_arg__fn_apply, 'flow_callee_choice__dynamic_call': flow_callee_choice__dynamic_call, 'flow_callee_choice__dynamic_fn': flow_callee_choice__dynamic_fn, 'flow_callee_choice__fn_apply': flow_callee_choice__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
