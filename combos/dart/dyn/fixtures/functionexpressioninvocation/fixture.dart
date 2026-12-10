import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynE.m');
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
    sink(r);
  }
}

Future<void> flow_invoke_arg__dynamic_call() async {
  p('fixture.dart:31:14 flow_invoke_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxDynFnE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:43:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:47:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_invoke_arg__dynamic_fn() async {
  p('fixture.dart:56:14 flow_invoke_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxApplyE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:68:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:72:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_invoke_arg__fn_apply() async {
  p('fixture.dart:81:14 flow_invoke_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:88:16 CtxDynI.m');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:93:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:97:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> flow_callee_choice__dynamic_call() async {
  p('fixture.dart:107:14 flow_callee_choice__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:114:14 ctxDynFnI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:119:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:123:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__dynamic_fn() async {
  p('fixture.dart:132:14 flow_callee_choice__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:139:14 ctxApplyI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:144:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:148:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__fn_apply() async {
  p('fixture.dart:157:14 flow_callee_choice__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:164:16 CtxDynC.m');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:169:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:173:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:183:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:190:14 ctxDynFnC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:195:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:199:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:208:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:215:14 ctxApplyC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:220:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:224:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:233:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:240:16 CtxDynSE.m');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:245:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:249:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

Future<void> flow_invoke_arg_string__dynamic_call() async {
  p('fixture.dart:259:14 flow_invoke_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:266:14 ctxDynFnSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:271:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:275:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__dynamic_fn() async {
  p('fixture.dart:284:14 flow_invoke_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:291:14 ctxApplySE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:296:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:300:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__fn_apply() async {
  p('fixture.dart:309:14 flow_invoke_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:316:16 CtxDynSC.m');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:321:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:325:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:335:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:342:14 ctxDynFnSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:347:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:351:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:360:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:367:14 ctxApplySC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:372:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:376:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:385:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__dynamic_call': flow_invoke_arg__dynamic_call, 'flow_invoke_arg__dynamic_fn': flow_invoke_arg__dynamic_fn, 'flow_invoke_arg__fn_apply': flow_invoke_arg__fn_apply, 'flow_callee_choice__dynamic_call': flow_callee_choice__dynamic_call, 'flow_callee_choice__dynamic_fn': flow_callee_choice__dynamic_fn, 'flow_callee_choice__fn_apply': flow_callee_choice__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_invoke_arg_string__dynamic_call': flow_invoke_arg_string__dynamic_call, 'flow_invoke_arg_string__dynamic_fn': flow_invoke_arg_string__dynamic_fn, 'flow_invoke_arg_string__fn_apply': flow_invoke_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
