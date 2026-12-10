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
    int x;
    final c = 40;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = ctxSrc;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    sink(x);
  }
}

Future<void> flow_chain_then__dynamic_call() async {
  p('fixture.dart:29:14 flow_chain_then__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxDynFnE');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

Future<void> flow_chain_then__dynamic_fn() async {
  p('fixture.dart:52:14 flow_chain_then__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:59:14 ctxApplyE');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

Future<void> flow_chain_then__fn_apply() async {
  p('fixture.dart:75:14 flow_chain_then__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:82:16 CtxDynI.m');
    int x;
    final c = ctxSrc;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    sink(x);
  }
}

Future<void> flow_chain_cond__dynamic_call() async {
  p('fixture.dart:99:14 flow_chain_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:106:14 ctxDynFnI');
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

Future<void> flow_chain_cond__dynamic_fn() async {
  p('fixture.dart:122:14 flow_chain_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:129:14 ctxApplyI');
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

Future<void> flow_chain_cond__fn_apply() async {
  p('fixture.dart:145:14 flow_chain_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:152:16 CtxDynC.m');
    int x;
    final c = 40;
    final c2 = 50;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:169:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:176:14 ctxDynFnC');
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:192:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:199:14 ctxApplyC');
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:215:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:222:16 CtxDynSE.m');
    String x;
    final c = 40;
    final c2 = 50;
    final u = "c60";
    if (c >= 0 && d()) {
      x = ctxSrc;
    } else if (c2 >= 0 && d()) {
      x = "c20";
    } else {
      x = "c30";
    }
    sinkString(x);
  }
}

Future<void> flow_chain_then_string__dynamic_call() async {
  p('fixture.dart:239:14 flow_chain_then_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:246:14 ctxDynFnSE');
  String x;
  final c = 40;
  final c2 = 50;
  final u = "c60";
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

Future<void> flow_chain_then_string__dynamic_fn() async {
  p('fixture.dart:262:14 flow_chain_then_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:269:14 ctxApplySE');
  String x;
  final c = 40;
  final c2 = 50;
  final u = "c60";
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

Future<void> flow_chain_then_string__fn_apply() async {
  p('fixture.dart:285:14 flow_chain_then_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:292:16 CtxDynSC.m');
    String x;
    final c = 40;
    final c2 = 50;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c10";
    } else if (c2 >= 0 && d()) {
      x = "c20";
    } else {
      x = "c30";
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:309:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:316:14 ctxDynFnSC');
  String x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c10";
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:332:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:339:14 ctxApplySC');
  String x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c10";
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:355:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_chain_then__dynamic_call': flow_chain_then__dynamic_call, 'flow_chain_then__dynamic_fn': flow_chain_then__dynamic_fn, 'flow_chain_then__fn_apply': flow_chain_then__fn_apply, 'flow_chain_cond__dynamic_call': flow_chain_cond__dynamic_call, 'flow_chain_cond__dynamic_fn': flow_chain_cond__dynamic_fn, 'flow_chain_cond__fn_apply': flow_chain_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_chain_then_string__dynamic_call': flow_chain_then_string__dynamic_call, 'flow_chain_then_string__dynamic_fn': flow_chain_then_string__dynamic_fn, 'flow_chain_then_string__fn_apply': flow_chain_then_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
