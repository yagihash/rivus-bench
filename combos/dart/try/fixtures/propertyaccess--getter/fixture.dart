import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__try_rethrow {
  final int _v;
  Gxflow_getter_field__try_rethrow(this._v);
  int get v {
    p('fixture.dart:13:11 Gxflow_getter_field__try_rethrow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:17:11 Gxflow_getter_field__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:23:6 ctxTryETryRethrow');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__try_rethrow(a).v;
    final y = Gxflow_getter_field__try_rethrow(b).w;
    sink(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_getter_field__try_rethrow() {
  p('fixture.dart:38:6 flow_getter_field__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxflow_getter_field__try_swallow {
  final int _v;
  Gxflow_getter_field__try_swallow(this._v);
  int get v {
    p('fixture.dart:49:11 Gxflow_getter_field__try_swallow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:53:11 Gxflow_getter_field__try_swallow.w');
    return _v + _v;
  }
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:59:5 ctxTryETrySwallow');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__try_swallow(a).v;
    final y = Gxflow_getter_field__try_swallow(b).w;
    sink(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_getter_field__try_swallow() {
  p('fixture.dart:74:6 flow_getter_field__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

class Gxflow_getter_field__try_return {
  final int _v;
  Gxflow_getter_field__try_return(this._v);
  int get v {
    p('fixture.dart:83:11 Gxflow_getter_field__try_return.v');
    return _v;
  }
  int get w {
    p('fixture.dart:87:11 Gxflow_getter_field__try_return.w');
    return _v + _v;
  }
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:93:5 ctxTryETryReturn');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__try_return(a).v;
    final y = Gxflow_getter_field__try_return(b).w;
    sink(x + y);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_getter_field__try_return() {
  p('fixture.dart:108:6 flow_getter_field__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxflow_getter_field__try_finally {
  final int _v;
  Gxflow_getter_field__try_finally(this._v);
  int get v {
    p('fixture.dart:119:11 Gxflow_getter_field__try_finally.v');
    return _v;
  }
  int get w {
    p('fixture.dart:123:11 Gxflow_getter_field__try_finally.w');
    return _v + _v;
  }
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:129:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__try_finally(a).v;
    final y = Gxflow_getter_field__try_finally(b).w;
    sink(x + y);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_getter_field__try_finally() {
  p('fixture.dart:145:6 flow_getter_field__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_1__try_rethrow {
  final int _v;
  Gxctrl_1__try_rethrow(this._v);
  int get v {
    p('fixture.dart:156:11 Gxctrl_1__try_rethrow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:160:11 Gxctrl_1__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:166:6 ctxTryCTryRethrow');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__try_rethrow(a).v;
    final y = Gxctrl_1__try_rethrow(b).w;
    sink(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:181:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxctrl_1__try_swallow {
  final int _v;
  Gxctrl_1__try_swallow(this._v);
  int get v {
    p('fixture.dart:192:11 Gxctrl_1__try_swallow.v');
    return _v;
  }
  int get w {
    p('fixture.dart:196:11 Gxctrl_1__try_swallow.w');
    return _v + _v;
  }
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:202:5 ctxTryCTrySwallow');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__try_swallow(a).v;
    final y = Gxctrl_1__try_swallow(b).w;
    sink(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:217:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

class Gxctrl_1__try_return {
  final int _v;
  Gxctrl_1__try_return(this._v);
  int get v {
    p('fixture.dart:226:11 Gxctrl_1__try_return.v');
    return _v;
  }
  int get w {
    p('fixture.dart:230:11 Gxctrl_1__try_return.w');
    return _v + _v;
  }
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:236:5 ctxTryCTryReturn');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__try_return(a).v;
    final y = Gxctrl_1__try_return(b).w;
    sink(x + y);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:251:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_1__try_finally {
  final int _v;
  Gxctrl_1__try_finally(this._v);
  int get v {
    p('fixture.dart:262:11 Gxctrl_1__try_finally.v');
    return _v;
  }
  int get w {
    p('fixture.dart:266:11 Gxctrl_1__try_finally.w');
    return _v + _v;
  }
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:272:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__try_finally(a).v;
    final y = Gxctrl_1__try_finally(b).w;
    sink(x + y);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:288:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxflow_getter_field_string__try_rethrow {
  final String _v;
  Gxflow_getter_field_string__try_rethrow(this._v);
  String get v {
    p('fixture.dart:299:14 Gxflow_getter_field_string__try_rethrow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:303:14 Gxflow_getter_field_string__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:309:6 ctxTrySETryRethrow');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__try_rethrow(a).v;
    final y = Gxflow_getter_field_string__try_rethrow(b).w;
    sinkString(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_getter_field_string__try_rethrow() {
  p('fixture.dart:324:6 flow_getter_field_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxflow_getter_field_string__try_swallow {
  final String _v;
  Gxflow_getter_field_string__try_swallow(this._v);
  String get v {
    p('fixture.dart:335:14 Gxflow_getter_field_string__try_swallow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:339:14 Gxflow_getter_field_string__try_swallow.w');
    return _v + _v;
  }
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:345:5 ctxTrySETrySwallow');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__try_swallow(a).v;
    final y = Gxflow_getter_field_string__try_swallow(b).w;
    sinkString(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_getter_field_string__try_swallow() {
  p('fixture.dart:360:6 flow_getter_field_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

class Gxflow_getter_field_string__try_return {
  final String _v;
  Gxflow_getter_field_string__try_return(this._v);
  String get v {
    p('fixture.dart:369:14 Gxflow_getter_field_string__try_return.v');
    return _v;
  }
  String get w {
    p('fixture.dart:373:14 Gxflow_getter_field_string__try_return.w');
    return _v + _v;
  }
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:379:5 ctxTrySETryReturn');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__try_return(a).v;
    final y = Gxflow_getter_field_string__try_return(b).w;
    sinkString(x + y);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_getter_field_string__try_return() {
  p('fixture.dart:394:6 flow_getter_field_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxflow_getter_field_string__try_finally {
  final String _v;
  Gxflow_getter_field_string__try_finally(this._v);
  String get v {
    p('fixture.dart:405:14 Gxflow_getter_field_string__try_finally.v');
    return _v;
  }
  String get w {
    p('fixture.dart:409:14 Gxflow_getter_field_string__try_finally.w');
    return _v + _v;
  }
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:415:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__try_finally(a).v;
    final y = Gxflow_getter_field_string__try_finally(b).w;
    sinkString(x + y);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_getter_field_string__try_finally() {
  p('fixture.dart:431:6 flow_getter_field_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_2__try_rethrow {
  final String _v;
  Gxctrl_2__try_rethrow(this._v);
  String get v {
    p('fixture.dart:442:14 Gxctrl_2__try_rethrow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:446:14 Gxctrl_2__try_rethrow.w');
    return _v + _v;
  }
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:452:6 ctxTrySCTryRethrow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__try_rethrow(a).v;
    final y = Gxctrl_2__try_rethrow(b).w;
    sinkString(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:467:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Gxctrl_2__try_swallow {
  final String _v;
  Gxctrl_2__try_swallow(this._v);
  String get v {
    p('fixture.dart:478:14 Gxctrl_2__try_swallow.v');
    return _v;
  }
  String get w {
    p('fixture.dart:482:14 Gxctrl_2__try_swallow.w');
    return _v + _v;
  }
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:488:5 ctxTrySCTrySwallow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__try_swallow(a).v;
    final y = Gxctrl_2__try_swallow(b).w;
    sinkString(x + y);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:503:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

class Gxctrl_2__try_return {
  final String _v;
  Gxctrl_2__try_return(this._v);
  String get v {
    p('fixture.dart:512:14 Gxctrl_2__try_return.v');
    return _v;
  }
  String get w {
    p('fixture.dart:516:14 Gxctrl_2__try_return.w');
    return _v + _v;
  }
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:522:5 ctxTrySCTryReturn');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__try_return(a).v;
    final y = Gxctrl_2__try_return(b).w;
    sinkString(x + y);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:537:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Gxctrl_2__try_finally {
  final String _v;
  Gxctrl_2__try_finally(this._v);
  String get v {
    p('fixture.dart:548:14 Gxctrl_2__try_finally.v');
    return _v;
  }
  String get w {
    p('fixture.dart:552:14 Gxctrl_2__try_finally.w');
    return _v + _v;
  }
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:558:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__try_finally(a).v;
    final y = Gxctrl_2__try_finally(b).w;
    sinkString(x + y);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:574:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__try_rethrow': flow_getter_field__try_rethrow, 'flow_getter_field__try_swallow': flow_getter_field__try_swallow, 'flow_getter_field__try_return': flow_getter_field__try_return, 'flow_getter_field__try_finally': flow_getter_field__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_getter_field_string__try_rethrow': flow_getter_field_string__try_rethrow, 'flow_getter_field_string__try_swallow': flow_getter_field_string__try_swallow, 'flow_getter_field_string__try_return': flow_getter_field_string__try_return, 'flow_getter_field_string__try_finally': flow_getter_field_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
