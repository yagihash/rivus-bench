import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__try_rethrow {
  int m(int a) {
    p('fixture.dart:11:7 Fxflow_null_aware_arg__try_rethrow.m');
    return a;
  }
}

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:17:6 ctxTryETryRethrow');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__try_rethrow();
    final Fxflow_null_aware_arg__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_null_aware_arg__try_rethrow() {
  p('fixture.dart:33:6 flow_null_aware_arg__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxflow_null_aware_arg__try_swallow {
  int m(int a) {
    p('fixture.dart:42:7 Fxflow_null_aware_arg__try_swallow.m');
    return a;
  }
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:48:5 ctxTryETrySwallow');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__try_swallow();
    final Fxflow_null_aware_arg__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_arg__try_swallow() {
  p('fixture.dart:64:6 flow_null_aware_arg__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

class Fxflow_null_aware_arg__try_return {
  int m(int a) {
    p('fixture.dart:71:7 Fxflow_null_aware_arg__try_return.m');
    return a;
  }
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:77:5 ctxTryETryReturn');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__try_return();
    final Fxflow_null_aware_arg__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_arg__try_return() {
  p('fixture.dart:93:6 flow_null_aware_arg__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_null_aware_arg__try_finally {
  int m(int a) {
    p('fixture.dart:102:7 Fxflow_null_aware_arg__try_finally.m');
    return a;
  }
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:108:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__try_finally();
    final Fxflow_null_aware_arg__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_null_aware_arg__try_finally() {
  p('fixture.dart:125:6 flow_null_aware_arg__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_1__try_rethrow {
  int m(int a) {
    p('fixture.dart:134:7 Fxctrl_1__try_rethrow.m');
    return a;
  }
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:140:6 ctxTryCTryRethrow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__try_rethrow();
    final Fxctrl_1__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:156:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxctrl_1__try_swallow {
  int m(int a) {
    p('fixture.dart:165:7 Fxctrl_1__try_swallow.m');
    return a;
  }
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:171:5 ctxTryCTrySwallow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__try_swallow();
    final Fxctrl_1__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:187:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

class Fxctrl_1__try_return {
  int m(int a) {
    p('fixture.dart:194:7 Fxctrl_1__try_return.m');
    return a;
  }
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:200:5 ctxTryCTryReturn');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__try_return();
    final Fxctrl_1__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:216:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_1__try_finally {
  int m(int a) {
    p('fixture.dart:225:7 Fxctrl_1__try_finally.m');
    return a;
  }
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:231:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__try_finally();
    final Fxctrl_1__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:248:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_null_aware_arg_string__try_rethrow {
  String m(String a) {
    p('fixture.dart:257:10 Fxflow_null_aware_arg_string__try_rethrow.m');
    return a;
  }
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:263:6 ctxTrySETryRethrow');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__try_rethrow();
    final Fxflow_null_aware_arg_string__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_null_aware_arg_string__try_rethrow() {
  p('fixture.dart:279:6 flow_null_aware_arg_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxflow_null_aware_arg_string__try_swallow {
  String m(String a) {
    p('fixture.dart:288:10 Fxflow_null_aware_arg_string__try_swallow.m');
    return a;
  }
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:294:5 ctxTrySETrySwallow');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__try_swallow();
    final Fxflow_null_aware_arg_string__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_arg_string__try_swallow() {
  p('fixture.dart:310:6 flow_null_aware_arg_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

class Fxflow_null_aware_arg_string__try_return {
  String m(String a) {
    p('fixture.dart:317:10 Fxflow_null_aware_arg_string__try_return.m');
    return a;
  }
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:323:5 ctxTrySETryReturn');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__try_return();
    final Fxflow_null_aware_arg_string__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_arg_string__try_return() {
  p('fixture.dart:339:6 flow_null_aware_arg_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_null_aware_arg_string__try_finally {
  String m(String a) {
    p('fixture.dart:348:10 Fxflow_null_aware_arg_string__try_finally.m');
    return a;
  }
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:354:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__try_finally();
    final Fxflow_null_aware_arg_string__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_null_aware_arg_string__try_finally() {
  p('fixture.dart:371:6 flow_null_aware_arg_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_2__try_rethrow {
  String m(String a) {
    p('fixture.dart:380:10 Fxctrl_2__try_rethrow.m');
    return a;
  }
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:386:6 ctxTrySCTryRethrow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__try_rethrow();
    final Fxctrl_2__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:402:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxctrl_2__try_swallow {
  String m(String a) {
    p('fixture.dart:411:10 Fxctrl_2__try_swallow.m');
    return a;
  }
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:417:5 ctxTrySCTrySwallow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__try_swallow();
    final Fxctrl_2__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:433:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

class Fxctrl_2__try_return {
  String m(String a) {
    p('fixture.dart:440:10 Fxctrl_2__try_return.m');
    return a;
  }
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:446:5 ctxTrySCTryReturn');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__try_return();
    final Fxctrl_2__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:462:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_2__try_finally {
  String m(String a) {
    p('fixture.dart:471:10 Fxctrl_2__try_finally.m');
    return a;
  }
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:477:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__try_finally();
    final Fxctrl_2__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:494:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__try_rethrow': flow_null_aware_arg__try_rethrow, 'flow_null_aware_arg__try_swallow': flow_null_aware_arg__try_swallow, 'flow_null_aware_arg__try_return': flow_null_aware_arg__try_return, 'flow_null_aware_arg__try_finally': flow_null_aware_arg__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_null_aware_arg_string__try_rethrow': flow_null_aware_arg_string__try_rethrow, 'flow_null_aware_arg_string__try_swallow': flow_null_aware_arg_string__try_swallow, 'flow_null_aware_arg_string__try_return': flow_null_aware_arg_string__try_return, 'flow_null_aware_arg_string__try_finally': flow_null_aware_arg_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
