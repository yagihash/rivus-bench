import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__try_rethrow {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:12:16 Ixflow_store_load__try_rethrow.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:16:17 Ixflow_store_load__try_rethrow.[]=');
    _v = x;
  }
}

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:22:6 ctxTryETryRethrow');
  try {
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__try_rethrow();
    b[0] = a;
    final r = b[1];
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_store_load__try_rethrow() {
  p('fixture.dart:37:6 flow_store_load__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Ixflow_store_load__try_swallow {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:47:16 Ixflow_store_load__try_swallow.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:51:17 Ixflow_store_load__try_swallow.[]=');
    _v = x;
  }
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:57:5 ctxTryETrySwallow');
  try {
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__try_swallow();
    b[0] = a;
    final r = b[1];
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_store_load__try_swallow() {
  p('fixture.dart:72:6 flow_store_load__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

class Ixflow_store_load__try_return {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:80:16 Ixflow_store_load__try_return.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:84:17 Ixflow_store_load__try_return.[]=');
    _v = x;
  }
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:90:5 ctxTryETryReturn');
  try {
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__try_return();
    b[0] = a;
    final r = b[1];
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_store_load__try_return() {
  p('fixture.dart:105:6 flow_store_load__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Ixflow_store_load__try_finally {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:115:16 Ixflow_store_load__try_finally.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:119:17 Ixflow_store_load__try_finally.[]=');
    _v = x;
  }
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:125:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__try_finally();
    b[0] = a;
    final r = b[1];
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_store_load__try_finally() {
  p('fixture.dart:141:6 flow_store_load__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Ixctrl_1__try_rethrow {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:151:16 Ixctrl_1__try_rethrow.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:155:17 Ixctrl_1__try_rethrow.[]=');
    _v = x;
  }
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:161:6 ctxTryCTryRethrow');
  try {
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__try_rethrow();
    b[0] = a;
    final r = b[1];
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:176:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Ixctrl_1__try_swallow {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:186:16 Ixctrl_1__try_swallow.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:190:17 Ixctrl_1__try_swallow.[]=');
    _v = x;
  }
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:196:5 ctxTryCTrySwallow');
  try {
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__try_swallow();
    b[0] = a;
    final r = b[1];
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:211:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

class Ixctrl_1__try_return {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:219:16 Ixctrl_1__try_return.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:223:17 Ixctrl_1__try_return.[]=');
    _v = x;
  }
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:229:5 ctxTryCTryReturn');
  try {
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__try_return();
    b[0] = a;
    final r = b[1];
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:244:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Ixctrl_1__try_finally {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:254:16 Ixctrl_1__try_finally.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:258:17 Ixctrl_1__try_finally.[]=');
    _v = x;
  }
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:264:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__try_finally();
    b[0] = a;
    final r = b[1];
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:280:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Ixflow_store_load_string__try_rethrow {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:290:19 Ixflow_store_load_string__try_rethrow.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:294:17 Ixflow_store_load_string__try_rethrow.[]=');
    _v = x;
  }
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:300:6 ctxTrySETryRethrow');
  try {
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__try_rethrow();
    b[0] = a;
    final r = b[1];
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_store_load_string__try_rethrow() {
  p('fixture.dart:315:6 flow_store_load_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Ixflow_store_load_string__try_swallow {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:325:19 Ixflow_store_load_string__try_swallow.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:329:17 Ixflow_store_load_string__try_swallow.[]=');
    _v = x;
  }
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:335:5 ctxTrySETrySwallow');
  try {
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__try_swallow();
    b[0] = a;
    final r = b[1];
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_store_load_string__try_swallow() {
  p('fixture.dart:350:6 flow_store_load_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

class Ixflow_store_load_string__try_return {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:358:19 Ixflow_store_load_string__try_return.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:362:17 Ixflow_store_load_string__try_return.[]=');
    _v = x;
  }
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:368:5 ctxTrySETryReturn');
  try {
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__try_return();
    b[0] = a;
    final r = b[1];
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_store_load_string__try_return() {
  p('fixture.dart:383:6 flow_store_load_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Ixflow_store_load_string__try_finally {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:393:19 Ixflow_store_load_string__try_finally.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:397:17 Ixflow_store_load_string__try_finally.[]=');
    _v = x;
  }
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:403:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__try_finally();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_store_load_string__try_finally() {
  p('fixture.dart:419:6 flow_store_load_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Ixctrl_2__try_rethrow {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:429:19 Ixctrl_2__try_rethrow.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:433:17 Ixctrl_2__try_rethrow.[]=');
    _v = x;
  }
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:439:6 ctxTrySCTryRethrow');
  try {
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__try_rethrow();
    b[0] = a;
    final r = b[1];
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:454:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Ixctrl_2__try_swallow {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:464:19 Ixctrl_2__try_swallow.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:468:17 Ixctrl_2__try_swallow.[]=');
    _v = x;
  }
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:474:5 ctxTrySCTrySwallow');
  try {
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__try_swallow();
    b[0] = a;
    final r = b[1];
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:489:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

class Ixctrl_2__try_return {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:497:19 Ixctrl_2__try_return.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:501:17 Ixctrl_2__try_return.[]=');
    _v = x;
  }
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:507:5 ctxTrySCTryReturn');
  try {
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__try_return();
    b[0] = a;
    final r = b[1];
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:522:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Ixctrl_2__try_finally {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:532:19 Ixctrl_2__try_finally.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:536:17 Ixctrl_2__try_finally.[]=');
    _v = x;
  }
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:542:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__try_finally();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:558:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__try_rethrow': flow_store_load__try_rethrow, 'flow_store_load__try_swallow': flow_store_load__try_swallow, 'flow_store_load__try_return': flow_store_load__try_return, 'flow_store_load__try_finally': flow_store_load__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_store_load_string__try_rethrow': flow_store_load_string__try_rethrow, 'flow_store_load_string__try_swallow': flow_store_load_string__try_swallow, 'flow_store_load_string__try_return': flow_store_load_string__try_return, 'flow_store_load_string__try_finally': flow_store_load_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
