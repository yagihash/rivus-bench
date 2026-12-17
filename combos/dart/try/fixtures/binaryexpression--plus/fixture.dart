import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:10:6 ctxTryETryRethrow');
  try {
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_left__try_rethrow() {
  p('fixture.dart:22:6 flow_left__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:30:5 ctxTryETrySwallow');
  try {
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_left__try_swallow() {
  p('fixture.dart:42:6 flow_left__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:48:5 ctxTryETryReturn');
  try {
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_left__try_return() {
  p('fixture.dart:60:6 flow_left__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:68:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_left__try_finally() {
  p('fixture.dart:81:6 flow_left__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:89:6 ctxTryCTryRethrow');
  try {
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:101:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:109:5 ctxTryCTrySwallow');
  try {
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:121:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:127:5 ctxTryCTryReturn');
  try {
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:139:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:147:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:160:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:168:6 ctxTrySETryRethrow');
  try {
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_left_string__try_rethrow() {
  p('fixture.dart:180:6 flow_left_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:188:5 ctxTrySETrySwallow');
  try {
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_left_string__try_swallow() {
  p('fixture.dart:200:6 flow_left_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:206:5 ctxTrySETryReturn');
  try {
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_left_string__try_return() {
  p('fixture.dart:218:6 flow_left_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:226:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_left_string__try_finally() {
  p('fixture.dart:239:6 flow_left_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:247:6 ctxTrySCTryRethrow');
  try {
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:259:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:267:5 ctxTrySCTrySwallow');
  try {
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:279:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:285:5 ctxTrySCTryReturn');
  try {
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:297:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:305:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:318:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__try_rethrow': flow_left__try_rethrow, 'flow_left__try_swallow': flow_left__try_swallow, 'flow_left__try_return': flow_left__try_return, 'flow_left__try_finally': flow_left__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_left_string__try_rethrow': flow_left_string__try_rethrow, 'flow_left_string__try_swallow': flow_left_string__try_swallow, 'flow_left_string__try_return': flow_left_string__try_return, 'flow_left_string__try_finally': flow_left_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
