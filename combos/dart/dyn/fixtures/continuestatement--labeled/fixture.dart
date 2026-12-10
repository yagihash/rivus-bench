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
    final c = 40;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = ctxSrc;
      }
      x = 30;
    }
    sink(x);
  }
}

Future<void> flow_continue_inner__dynamic_call() async {
  p('fixture.dart:31:14 flow_continue_inner__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxDynFnE');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

Future<void> flow_continue_inner__dynamic_fn() async {
  p('fixture.dart:56:14 flow_continue_inner__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxApplyE');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

Future<void> flow_continue_inner__fn_apply() async {
  p('fixture.dart:81:14 flow_continue_inner__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:88:16 CtxDynI.m');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    sink(x);
  }
}

Future<void> flow_continue_outer_cond__dynamic_call() async {
  p('fixture.dart:107:14 flow_continue_outer_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:114:14 ctxDynFnI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

Future<void> flow_continue_outer_cond__dynamic_fn() async {
  p('fixture.dart:132:14 flow_continue_outer_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:139:14 ctxApplyI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

Future<void> flow_continue_outer_cond__fn_apply() async {
  p('fixture.dart:157:14 flow_continue_outer_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:164:16 CtxDynC.m');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    sink(x);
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
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:208:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:215:14 ctxApplyC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:233:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:240:16 CtxDynSE.m');
    var x = "c10";
    final c = 40;
    final u = "c50";
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = ctxSrc;
      }
      x = "c30";
    }
    sinkString(x);
  }
}

Future<void> flow_continue_inner_string__dynamic_call() async {
  p('fixture.dart:259:14 flow_continue_inner_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:266:14 ctxDynFnSE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = "c30";
  }
  sinkString(x);
}

Future<void> flow_continue_inner_string__dynamic_fn() async {
  p('fixture.dart:284:14 flow_continue_inner_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:291:14 ctxApplySE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = "c30";
  }
  sinkString(x);
}

Future<void> flow_continue_inner_string__fn_apply() async {
  p('fixture.dart:309:14 flow_continue_inner_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:316:16 CtxDynSC.m');
    var x = "c10";
    final c = 40;
    final u = ctxSrc;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = "c20";
      }
      x = "c30";
    }
    sinkString(x);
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
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = "c20";
    }
    x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:360:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:367:14 ctxApplySC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = "c20";
    }
    x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:385:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_inner__dynamic_call': flow_continue_inner__dynamic_call, 'flow_continue_inner__dynamic_fn': flow_continue_inner__dynamic_fn, 'flow_continue_inner__fn_apply': flow_continue_inner__fn_apply, 'flow_continue_outer_cond__dynamic_call': flow_continue_outer_cond__dynamic_call, 'flow_continue_outer_cond__dynamic_fn': flow_continue_outer_cond__dynamic_fn, 'flow_continue_outer_cond__fn_apply': flow_continue_outer_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_continue_inner_string__dynamic_call': flow_continue_inner_string__dynamic_call, 'flow_continue_inner_string__dynamic_fn': flow_continue_inner_string__dynamic_fn, 'flow_continue_inner_string__fn_apply': flow_continue_inner_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
