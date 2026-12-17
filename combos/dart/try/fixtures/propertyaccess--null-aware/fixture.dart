import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_null_aware_field__try_rethrow {
  final int _v;
  Gxflow_null_aware_field__try_rethrow(this._v);
  int get v {
    p('fixture.dart:13:11 Gxflow_null_aware_field__try_rethrow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:17:11 Gxflow_null_aware_field__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:23:6 ctxTryETryRethrow');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__try_rethrow(a);
    final Gxflow_null_aware_field__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_null_aware_field__try_rethrow() {
  p('fixture.dart:39:6 flow_null_aware_field__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxflow_null_aware_field__try_swallow {
  final int _v;
  Gxflow_null_aware_field__try_swallow(this._v);
  int get v {
    p('fixture.dart:50:11 Gxflow_null_aware_field__try_swallow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:54:11 Gxflow_null_aware_field__try_swallow.w');
    return _v + _v;
  }
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:60:5 ctxTryETrySwallow');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__try_swallow(a);
    final Gxflow_null_aware_field__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_field__try_swallow() {
  p('fixture.dart:76:6 flow_null_aware_field__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

class Gxflow_null_aware_field__try_return {
  final int _v;
  Gxflow_null_aware_field__try_return(this._v);
  int get v {
    p('fixture.dart:85:11 Gxflow_null_aware_field__try_return.v');
    return _v;
  }
  int get w {
    p('fixture.dart:89:11 Gxflow_null_aware_field__try_return.w');
    return _v + _v;
  }
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:95:5 ctxTryETryReturn');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__try_return(a);
    final Gxflow_null_aware_field__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_field__try_return() {
  p('fixture.dart:111:6 flow_null_aware_field__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxflow_null_aware_field__try_finally {
  final int _v;
  Gxflow_null_aware_field__try_finally(this._v);
  int get v {
    p('fixture.dart:122:11 Gxflow_null_aware_field__try_finally.v');
    return _v;
  }
  int get w {
    p('fixture.dart:126:11 Gxflow_null_aware_field__try_finally.w');
    return _v + _v;
  }
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:132:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__try_finally(a);
    final Gxflow_null_aware_field__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_null_aware_field__try_finally() {
  p('fixture.dart:149:6 flow_null_aware_field__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_1__try_rethrow {
  final int _v;
  Gxctrl_1__try_rethrow(this._v);
  int get v {
    p('fixture.dart:160:11 Gxctrl_1__try_rethrow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:164:11 Gxctrl_1__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:170:6 ctxTryCTryRethrow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__try_rethrow(a);
    final Gxctrl_1__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:186:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxctrl_1__try_swallow {
  final int _v;
  Gxctrl_1__try_swallow(this._v);
  int get v {
    p('fixture.dart:197:11 Gxctrl_1__try_swallow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:201:11 Gxctrl_1__try_swallow.w');
    return _v + _v;
  }
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:207:5 ctxTryCTrySwallow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__try_swallow(a);
    final Gxctrl_1__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:223:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

class Gxctrl_1__try_return {
  final int _v;
  Gxctrl_1__try_return(this._v);
  int get v {
    p('fixture.dart:232:11 Gxctrl_1__try_return.v');
    return _v;
  }
  int get w {
    p('fixture.dart:236:11 Gxctrl_1__try_return.w');
    return _v + _v;
  }
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:242:5 ctxTryCTryReturn');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__try_return(a);
    final Gxctrl_1__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:258:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_1__try_finally {
  final int _v;
  Gxctrl_1__try_finally(this._v);
  int get v {
    p('fixture.dart:269:11 Gxctrl_1__try_finally.v');
    return _v;
  }
  int get w {
    p('fixture.dart:273:11 Gxctrl_1__try_finally.w');
    return _v + _v;
  }
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:279:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__try_finally(a);
    final Gxctrl_1__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:296:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxflow_null_aware_field_string__try_rethrow {
  final String _v;
  Gxflow_null_aware_field_string__try_rethrow(this._v);
  String get v {
    p('fixture.dart:307:14 Gxflow_null_aware_field_string__try_rethrow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:311:14 Gxflow_null_aware_field_string__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:317:6 ctxTrySETryRethrow');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__try_rethrow(a);
    final Gxflow_null_aware_field_string__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_null_aware_field_string__try_rethrow() {
  p('fixture.dart:333:6 flow_null_aware_field_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxflow_null_aware_field_string__try_swallow {
  final String _v;
  Gxflow_null_aware_field_string__try_swallow(this._v);
  String get v {
    p('fixture.dart:344:14 Gxflow_null_aware_field_string__try_swallow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:348:14 Gxflow_null_aware_field_string__try_swallow.w');
    return _v + _v;
  }
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:354:5 ctxTrySETrySwallow');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__try_swallow(a);
    final Gxflow_null_aware_field_string__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_field_string__try_swallow() {
  p('fixture.dart:370:6 flow_null_aware_field_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

class Gxflow_null_aware_field_string__try_return {
  final String _v;
  Gxflow_null_aware_field_string__try_return(this._v);
  String get v {
    p('fixture.dart:379:14 Gxflow_null_aware_field_string__try_return.v');
    return _v;
  }
  String get w {
    p('fixture.dart:383:14 Gxflow_null_aware_field_string__try_return.w');
    return _v + _v;
  }
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:389:5 ctxTrySETryReturn');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__try_return(a);
    final Gxflow_null_aware_field_string__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_null_aware_field_string__try_return() {
  p('fixture.dart:405:6 flow_null_aware_field_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxflow_null_aware_field_string__try_finally {
  final String _v;
  Gxflow_null_aware_field_string__try_finally(this._v);
  String get v {
    p('fixture.dart:416:14 Gxflow_null_aware_field_string__try_finally.v');
    return _v;
  }
  String get w {
    p('fixture.dart:420:14 Gxflow_null_aware_field_string__try_finally.w');
    return _v + _v;
  }
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:426:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__try_finally(a);
    final Gxflow_null_aware_field_string__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_null_aware_field_string__try_finally() {
  p('fixture.dart:443:6 flow_null_aware_field_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_2__try_rethrow {
  final String _v;
  Gxctrl_2__try_rethrow(this._v);
  String get v {
    p('fixture.dart:454:14 Gxctrl_2__try_rethrow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:458:14 Gxctrl_2__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:464:6 ctxTrySCTryRethrow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__try_rethrow(a);
    final Gxctrl_2__try_rethrow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:480:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxctrl_2__try_swallow {
  final String _v;
  Gxctrl_2__try_swallow(this._v);
  String get v {
    p('fixture.dart:491:14 Gxctrl_2__try_swallow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:495:14 Gxctrl_2__try_swallow.w');
    return _v + _v;
  }
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:501:5 ctxTrySCTrySwallow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__try_swallow(a);
    final Gxctrl_2__try_swallow? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:517:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

class Gxctrl_2__try_return {
  final String _v;
  Gxctrl_2__try_return(this._v);
  String get v {
    p('fixture.dart:526:14 Gxctrl_2__try_return.v');
    return _v;
  }
  String get w {
    p('fixture.dart:530:14 Gxctrl_2__try_return.w');
    return _v + _v;
  }
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:536:5 ctxTrySCTryReturn');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__try_return(a);
    final Gxctrl_2__try_return? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:552:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_2__try_finally {
  final String _v;
  Gxctrl_2__try_finally(this._v);
  String get v {
    p('fixture.dart:563:14 Gxctrl_2__try_finally.v');
    return _v;
  }
  String get w {
    p('fixture.dart:567:14 Gxctrl_2__try_finally.w');
    return _v + _v;
  }
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:573:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__try_finally(a);
    final Gxctrl_2__try_finally? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:590:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__try_rethrow': flow_null_aware_field__try_rethrow, 'flow_null_aware_field__try_swallow': flow_null_aware_field__try_swallow, 'flow_null_aware_field__try_return': flow_null_aware_field__try_return, 'flow_null_aware_field__try_finally': flow_null_aware_field__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_null_aware_field_string__try_rethrow': flow_null_aware_field_string__try_rethrow, 'flow_null_aware_field_string__try_swallow': flow_null_aware_field_string__try_swallow, 'flow_null_aware_field_string__try_return': flow_null_aware_field_string__try_return, 'flow_null_aware_field_string__try_finally': flow_null_aware_field_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
