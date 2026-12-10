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
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> flow_catch_int__dynamic_call() async {
  p('fixture.dart:33:14 flow_catch_int__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxDynFnE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_int__dynamic_fn() async {
  p('fixture.dart:60:14 flow_catch_int__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxApplyE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_int__fn_apply() async {
  p('fixture.dart:87:14 flow_catch_int__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:94:16 CtxDynI.m');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    try {
      if (c >= 0 && d()) {
        throw 30;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> flow_catch_cond__dynamic_call() async {
  p('fixture.dart:115:14 flow_catch_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:122:14 ctxDynFnI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_cond__dynamic_fn() async {
  p('fixture.dart:142:14 flow_catch_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:149:14 ctxApplyI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_cond__fn_apply() async {
  p('fixture.dart:169:14 flow_catch_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:176:16 CtxDynC.m');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 30;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:197:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:204:14 ctxDynFnC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:224:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:231:14 ctxApplyC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:251:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:258:16 CtxDynSE.m');
    var x = "c10";
    final c = 40;
    final u = "c50";
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = "c20";
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

Future<void> flow_catch_int_string__dynamic_call() async {
  p('fixture.dart:279:14 flow_catch_int_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:286:14 ctxDynFnSE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_catch_int_string__dynamic_fn() async {
  p('fixture.dart:306:14 flow_catch_int_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:313:14 ctxApplySE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_catch_int_string__fn_apply() async {
  p('fixture.dart:333:14 flow_catch_int_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:340:16 CtxDynSC.m');
    var x = "c10";
    final c = 40;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw "c30";
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = "c20";
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:361:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:368:14 ctxDynFnSC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c30";
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:388:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:395:14 ctxApplySC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c30";
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:415:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_int__dynamic_call': flow_catch_int__dynamic_call, 'flow_catch_int__dynamic_fn': flow_catch_int__dynamic_fn, 'flow_catch_int__fn_apply': flow_catch_int__fn_apply, 'flow_catch_cond__dynamic_call': flow_catch_cond__dynamic_call, 'flow_catch_cond__dynamic_fn': flow_catch_cond__dynamic_fn, 'flow_catch_cond__fn_apply': flow_catch_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_catch_int_string__dynamic_call': flow_catch_int_string__dynamic_call, 'flow_catch_int_string__dynamic_fn': flow_catch_int_string__dynamic_fn, 'flow_catch_int_string__fn_apply': flow_catch_int_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
