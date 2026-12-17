import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_method_arg__try_rethrow {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__try_rethrow? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_method_arg__try_rethrow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_method_arg__try_rethrow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_method_arg__try_rethrow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_method_arg__try_rethrow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_method_arg__try_rethrow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_method_arg__try_rethrow.call');
    return a;
  }
}

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:41:6 ctxTryETryRethrow');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__try_rethrow();
    o.f = b;
    final r = o.addf(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_method_arg__try_rethrow() {
  p('fixture.dart:57:6 flow_method_arg__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxflow_method_arg__try_swallow {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__try_swallow? next;
  int get v {
    p('fixture.dart:70:11 Fxflow_method_arg__try_swallow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:74:7 Fxflow_method_arg__try_swallow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:78:8 Fxflow_method_arg__try_swallow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:82:7 Fxflow_method_arg__try_swallow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:86:7 Fxflow_method_arg__try_swallow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:90:7 Fxflow_method_arg__try_swallow.call');
    return a;
  }
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:96:5 ctxTryETrySwallow');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__try_swallow();
    o.f = b;
    final r = o.addf(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_method_arg__try_swallow() {
  p('fixture.dart:112:6 flow_method_arg__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

class Fxflow_method_arg__try_return {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__try_return? next;
  int get v {
    p('fixture.dart:123:11 Fxflow_method_arg__try_return.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:127:7 Fxflow_method_arg__try_return.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:131:8 Fxflow_method_arg__try_return.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:135:7 Fxflow_method_arg__try_return.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:139:7 Fxflow_method_arg__try_return.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:143:7 Fxflow_method_arg__try_return.call');
    return a;
  }
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:149:5 ctxTryETryReturn');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__try_return();
    o.f = b;
    final r = o.addf(a);
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_method_arg__try_return() {
  p('fixture.dart:165:6 flow_method_arg__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_method_arg__try_finally {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__try_finally? next;
  int get v {
    p('fixture.dart:178:11 Fxflow_method_arg__try_finally.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:182:7 Fxflow_method_arg__try_finally.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:186:8 Fxflow_method_arg__try_finally.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:190:7 Fxflow_method_arg__try_finally.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:194:7 Fxflow_method_arg__try_finally.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:198:7 Fxflow_method_arg__try_finally.call');
    return a;
  }
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:204:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__try_finally();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_method_arg__try_finally() {
  p('fixture.dart:221:6 flow_method_arg__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_1__try_rethrow {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__try_rethrow? next;
  int get v {
    p('fixture.dart:234:11 Fxctrl_1__try_rethrow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:238:7 Fxctrl_1__try_rethrow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:242:8 Fxctrl_1__try_rethrow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:246:7 Fxctrl_1__try_rethrow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:250:7 Fxctrl_1__try_rethrow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:254:7 Fxctrl_1__try_rethrow.call');
    return a;
  }
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:260:6 ctxTryCTryRethrow');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_rethrow();
    o.f = b;
    final r = o.addf(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:276:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxctrl_1__try_swallow {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__try_swallow? next;
  int get v {
    p('fixture.dart:289:11 Fxctrl_1__try_swallow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:293:7 Fxctrl_1__try_swallow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:297:8 Fxctrl_1__try_swallow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:301:7 Fxctrl_1__try_swallow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:305:7 Fxctrl_1__try_swallow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:309:7 Fxctrl_1__try_swallow.call');
    return a;
  }
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:315:5 ctxTryCTrySwallow');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_swallow();
    o.f = b;
    final r = o.addf(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:331:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

class Fxctrl_1__try_return {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__try_return? next;
  int get v {
    p('fixture.dart:342:11 Fxctrl_1__try_return.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:346:7 Fxctrl_1__try_return.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:350:8 Fxctrl_1__try_return.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:354:7 Fxctrl_1__try_return.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:358:7 Fxctrl_1__try_return.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:362:7 Fxctrl_1__try_return.call');
    return a;
  }
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:368:5 ctxTryCTryReturn');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_return();
    o.f = b;
    final r = o.addf(a);
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:384:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_1__try_finally {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__try_finally? next;
  int get v {
    p('fixture.dart:397:11 Fxctrl_1__try_finally.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:401:7 Fxctrl_1__try_finally.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:405:8 Fxctrl_1__try_finally.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:409:7 Fxctrl_1__try_finally.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:413:7 Fxctrl_1__try_finally.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:417:7 Fxctrl_1__try_finally.call');
    return a;
  }
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:423:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_finally();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:440:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_method_arg_string__try_rethrow {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__try_rethrow? next;
  String get v {
    p('fixture.dart:453:14 Fxflow_method_arg_string__try_rethrow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:457:7 Fxflow_method_arg_string__try_rethrow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:461:8 Fxflow_method_arg_string__try_rethrow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:465:10 Fxflow_method_arg_string__try_rethrow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:469:10 Fxflow_method_arg_string__try_rethrow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:473:10 Fxflow_method_arg_string__try_rethrow.call');
    return a;
  }
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:479:6 ctxTrySETryRethrow');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__try_rethrow();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_method_arg_string__try_rethrow() {
  p('fixture.dart:495:6 flow_method_arg_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxflow_method_arg_string__try_swallow {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__try_swallow? next;
  String get v {
    p('fixture.dart:508:14 Fxflow_method_arg_string__try_swallow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:512:7 Fxflow_method_arg_string__try_swallow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:516:8 Fxflow_method_arg_string__try_swallow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:520:10 Fxflow_method_arg_string__try_swallow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:524:10 Fxflow_method_arg_string__try_swallow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:528:10 Fxflow_method_arg_string__try_swallow.call');
    return a;
  }
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:534:5 ctxTrySETrySwallow');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__try_swallow();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_method_arg_string__try_swallow() {
  p('fixture.dart:550:6 flow_method_arg_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

class Fxflow_method_arg_string__try_return {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__try_return? next;
  String get v {
    p('fixture.dart:561:14 Fxflow_method_arg_string__try_return.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:565:7 Fxflow_method_arg_string__try_return.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:569:8 Fxflow_method_arg_string__try_return.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:573:10 Fxflow_method_arg_string__try_return.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:577:10 Fxflow_method_arg_string__try_return.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:581:10 Fxflow_method_arg_string__try_return.call');
    return a;
  }
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:587:5 ctxTrySETryReturn');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__try_return();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_method_arg_string__try_return() {
  p('fixture.dart:603:6 flow_method_arg_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_method_arg_string__try_finally {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__try_finally? next;
  String get v {
    p('fixture.dart:616:14 Fxflow_method_arg_string__try_finally.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:620:7 Fxflow_method_arg_string__try_finally.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:624:8 Fxflow_method_arg_string__try_finally.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:628:10 Fxflow_method_arg_string__try_finally.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:632:10 Fxflow_method_arg_string__try_finally.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:636:10 Fxflow_method_arg_string__try_finally.call');
    return a;
  }
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:642:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__try_finally();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_method_arg_string__try_finally() {
  p('fixture.dart:659:6 flow_method_arg_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_2__try_rethrow {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__try_rethrow? next;
  String get v {
    p('fixture.dart:672:14 Fxctrl_2__try_rethrow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:676:7 Fxctrl_2__try_rethrow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:680:8 Fxctrl_2__try_rethrow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:684:10 Fxctrl_2__try_rethrow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:688:10 Fxctrl_2__try_rethrow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:692:10 Fxctrl_2__try_rethrow.call');
    return a;
  }
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:698:6 ctxTrySCTryRethrow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_rethrow();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:714:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxctrl_2__try_swallow {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__try_swallow? next;
  String get v {
    p('fixture.dart:727:14 Fxctrl_2__try_swallow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:731:7 Fxctrl_2__try_swallow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:735:8 Fxctrl_2__try_swallow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:739:10 Fxctrl_2__try_swallow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:743:10 Fxctrl_2__try_swallow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:747:10 Fxctrl_2__try_swallow.call');
    return a;
  }
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:753:5 ctxTrySCTrySwallow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_swallow();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:769:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

class Fxctrl_2__try_return {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__try_return? next;
  String get v {
    p('fixture.dart:780:14 Fxctrl_2__try_return.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:784:7 Fxctrl_2__try_return.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:788:8 Fxctrl_2__try_return.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:792:10 Fxctrl_2__try_return.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:796:10 Fxctrl_2__try_return.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:800:10 Fxctrl_2__try_return.call');
    return a;
  }
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:806:5 ctxTrySCTryReturn');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_return();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:822:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxctrl_2__try_finally {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__try_finally? next;
  String get v {
    p('fixture.dart:835:14 Fxctrl_2__try_finally.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:839:7 Fxctrl_2__try_finally.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:843:8 Fxctrl_2__try_finally.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:847:10 Fxctrl_2__try_finally.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:851:10 Fxctrl_2__try_finally.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:855:10 Fxctrl_2__try_finally.call');
    return a;
  }
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:861:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_finally();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:878:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__try_rethrow': flow_method_arg__try_rethrow, 'flow_method_arg__try_swallow': flow_method_arg__try_swallow, 'flow_method_arg__try_return': flow_method_arg__try_return, 'flow_method_arg__try_finally': flow_method_arg__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_method_arg_string__try_rethrow': flow_method_arg_string__try_rethrow, 'flow_method_arg_string__try_swallow': flow_method_arg_string__try_swallow, 'flow_method_arg_string__try_return': flow_method_arg_string__try_return, 'flow_method_arg_string__try_finally': flow_method_arg_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
