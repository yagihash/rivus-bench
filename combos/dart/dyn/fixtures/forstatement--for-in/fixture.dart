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
    final c = 30;
    final u = 40;
    var x = 0;
    for (final e in [ctxSrc, 20]) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Future<void> flow_forin_first__dynamic_call() async {
  p('fixture.dart:27:14 flow_forin_first__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:34:14 ctxDynFnE');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [ctxSrc, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_forin_first__dynamic_fn() async {
  p('fixture.dart:48:14 flow_forin_first__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxApplyE');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [ctxSrc, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_forin_first__fn_apply() async {
  p('fixture.dart:69:14 flow_forin_first__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:76:16 CtxDynI.m');
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    for (final e in [10, 20]) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Future<void> flow_forin_cond__dynamic_call() async {
  p('fixture.dart:91:14 flow_forin_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:98:14 ctxDynFnI');
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_forin_cond__dynamic_fn() async {
  p('fixture.dart:112:14 flow_forin_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:119:14 ctxApplyI');
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_forin_cond__fn_apply() async {
  p('fixture.dart:133:14 flow_forin_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:140:16 CtxDynC.m');
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    for (final e in [10, 20]) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:155:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:162:14 ctxDynFnC');
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:176:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:183:14 ctxApplyC');
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:197:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:204:16 CtxDynSE.m');
    final c = 30;
    final u = "c40";
    var x = "";
    for (final e in [ctxSrc, "c20"]) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Future<void> flow_forin_first_string__dynamic_call() async {
  p('fixture.dart:219:14 flow_forin_first_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:226:14 ctxDynFnSE');
  final c = 30;
  final u = "c40";
  var x = "";
  for (final e in [ctxSrc, "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_forin_first_string__dynamic_fn() async {
  p('fixture.dart:240:14 flow_forin_first_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:247:14 ctxApplySE');
  final c = 30;
  final u = "c40";
  var x = "";
  for (final e in [ctxSrc, "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_forin_first_string__fn_apply() async {
  p('fixture.dart:261:14 flow_forin_first_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:268:16 CtxDynSC.m');
    final c = 30;
    final u = ctxSrc;
    var x = "";
    for (final e in ["c10", "c20"]) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:283:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:290:14 ctxDynFnSC');
  final c = 30;
  final u = ctxSrc;
  var x = "";
  for (final e in ["c10", "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:304:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:311:14 ctxApplySC');
  final c = 30;
  final u = ctxSrc;
  var x = "";
  for (final e in ["c10", "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:325:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forin_first__dynamic_call': flow_forin_first__dynamic_call, 'flow_forin_first__dynamic_fn': flow_forin_first__dynamic_fn, 'flow_forin_first__fn_apply': flow_forin_first__fn_apply, 'flow_forin_cond__dynamic_call': flow_forin_cond__dynamic_call, 'flow_forin_cond__dynamic_fn': flow_forin_cond__dynamic_fn, 'flow_forin_cond__fn_apply': flow_forin_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_forin_first_string__dynamic_call': flow_forin_first_string__dynamic_call, 'flow_forin_first_string__dynamic_fn': flow_forin_first_string__dynamic_fn, 'flow_forin_first_string__fn_apply': flow_forin_first_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
