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
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sink(x);
  }
}

Future<void> flow_continue_do_after__dynamic_call() async {
  p('fixture.dart:29:14 flow_continue_do_after__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxDynFnE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_after__dynamic_fn() async {
  p('fixture.dart:52:14 flow_continue_do_after__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:59:14 ctxApplyE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_after__fn_apply() async {
  p('fixture.dart:75:14 flow_continue_do_after__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:82:16 CtxDynI.m');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  }
}

Future<void> flow_continue_do_cond__dynamic_call() async {
  p('fixture.dart:99:14 flow_continue_do_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:106:14 ctxDynFnI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_cond__dynamic_fn() async {
  p('fixture.dart:122:14 flow_continue_do_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:129:14 ctxApplyI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_cond__fn_apply() async {
  p('fixture.dart:145:14 flow_continue_do_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:152:16 CtxDynC.m');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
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
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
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
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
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
    var x = "c10";
    final c = 30;
    final u = "c40";
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sinkString(x);
  }
}

Future<void> flow_continue_do_after_string__dynamic_call() async {
  p('fixture.dart:239:14 flow_continue_do_after_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:246:14 ctxDynFnSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

Future<void> flow_continue_do_after_string__dynamic_fn() async {
  p('fixture.dart:262:14 flow_continue_do_after_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:269:14 ctxApplySE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

Future<void> flow_continue_do_after_string__fn_apply() async {
  p('fixture.dart:285:14 flow_continue_do_after_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:292:16 CtxDynSC.m');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = "c20";
    } while (n < 2);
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
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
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
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:355:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_do_after__dynamic_call': flow_continue_do_after__dynamic_call, 'flow_continue_do_after__dynamic_fn': flow_continue_do_after__dynamic_fn, 'flow_continue_do_after__fn_apply': flow_continue_do_after__fn_apply, 'flow_continue_do_cond__dynamic_call': flow_continue_do_cond__dynamic_call, 'flow_continue_do_cond__dynamic_fn': flow_continue_do_cond__dynamic_fn, 'flow_continue_do_cond__fn_apply': flow_continue_do_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_continue_do_after_string__dynamic_call': flow_continue_do_after_string__dynamic_call, 'flow_continue_do_after_string__dynamic_fn': flow_continue_do_after_string__dynamic_fn, 'flow_continue_do_after_string__fn_apply': flow_continue_do_after_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
