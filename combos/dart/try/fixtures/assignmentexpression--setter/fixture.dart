import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_setter_arg__try_rethrow {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__try_rethrow? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_setter_arg__try_rethrow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_setter_arg__try_rethrow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_setter_arg__try_rethrow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_setter_arg__try_rethrow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_setter_arg__try_rethrow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_setter_arg__try_rethrow.call');
    return a;
  }
}

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:41:6 ctxTryETryRethrow');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__try_rethrow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_setter_arg__try_rethrow() {
  p('fixture.dart:58:6 flow_setter_arg__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxflow_setter_arg__try_swallow {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__try_swallow? next;
  int get v {
    p('fixture.dart:71:11 Fxflow_setter_arg__try_swallow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:75:7 Fxflow_setter_arg__try_swallow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:79:8 Fxflow_setter_arg__try_swallow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:83:7 Fxflow_setter_arg__try_swallow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:87:7 Fxflow_setter_arg__try_swallow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:91:7 Fxflow_setter_arg__try_swallow.call');
    return a;
  }
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:97:5 ctxTryETrySwallow');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__try_swallow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_setter_arg__try_swallow() {
  p('fixture.dart:114:6 flow_setter_arg__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

class Fxflow_setter_arg__try_return {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__try_return? next;
  int get v {
    p('fixture.dart:125:11 Fxflow_setter_arg__try_return.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:129:7 Fxflow_setter_arg__try_return.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:133:8 Fxflow_setter_arg__try_return.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:137:7 Fxflow_setter_arg__try_return.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:141:7 Fxflow_setter_arg__try_return.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:145:7 Fxflow_setter_arg__try_return.call');
    return a;
  }
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:151:5 ctxTryETryReturn');
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__try_return();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_setter_arg__try_return() {
  p('fixture.dart:168:6 flow_setter_arg__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_setter_arg__try_finally {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__try_finally? next;
  int get v {
    p('fixture.dart:181:11 Fxflow_setter_arg__try_finally.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:185:7 Fxflow_setter_arg__try_finally.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:189:8 Fxflow_setter_arg__try_finally.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:193:7 Fxflow_setter_arg__try_finally.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:197:7 Fxflow_setter_arg__try_finally.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:201:7 Fxflow_setter_arg__try_finally.call');
    return a;
  }
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:207:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__try_finally();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_setter_arg__try_finally() {
  p('fixture.dart:225:6 flow_setter_arg__try_finally');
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
    p('fixture.dart:238:11 Fxctrl_1__try_rethrow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:242:7 Fxctrl_1__try_rethrow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:246:8 Fxctrl_1__try_rethrow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:250:7 Fxctrl_1__try_rethrow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:254:7 Fxctrl_1__try_rethrow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:258:7 Fxctrl_1__try_rethrow.call');
    return a;
  }
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:264:6 ctxTryCTryRethrow');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_rethrow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:281:6 ctrl_1__try_rethrow');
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
    p('fixture.dart:294:11 Fxctrl_1__try_swallow.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:298:7 Fxctrl_1__try_swallow.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:302:8 Fxctrl_1__try_swallow.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:306:7 Fxctrl_1__try_swallow.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:310:7 Fxctrl_1__try_swallow.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:314:7 Fxctrl_1__try_swallow.call');
    return a;
  }
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:320:5 ctxTryCTrySwallow');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_swallow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:337:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

class Fxctrl_1__try_return {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__try_return? next;
  int get v {
    p('fixture.dart:348:11 Fxctrl_1__try_return.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:352:7 Fxctrl_1__try_return.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:356:8 Fxctrl_1__try_return.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:360:7 Fxctrl_1__try_return.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:364:7 Fxctrl_1__try_return.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:368:7 Fxctrl_1__try_return.call');
    return a;
  }
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:374:5 ctxTryCTryReturn');
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_return();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:391:6 ctrl_1__try_return');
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
    p('fixture.dart:404:11 Fxctrl_1__try_finally.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:408:7 Fxctrl_1__try_finally.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:412:8 Fxctrl_1__try_finally.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:416:7 Fxctrl_1__try_finally.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:420:7 Fxctrl_1__try_finally.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:424:7 Fxctrl_1__try_finally.call');
    return a;
  }
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:430:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__try_finally();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:448:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_setter_arg_string__try_rethrow {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__try_rethrow? next;
  String get v {
    p('fixture.dart:461:14 Fxflow_setter_arg_string__try_rethrow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:465:7 Fxflow_setter_arg_string__try_rethrow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:469:8 Fxflow_setter_arg_string__try_rethrow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:473:10 Fxflow_setter_arg_string__try_rethrow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:477:10 Fxflow_setter_arg_string__try_rethrow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:481:10 Fxflow_setter_arg_string__try_rethrow.call');
    return a;
  }
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:487:6 ctxTrySETryRethrow');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__try_rethrow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_setter_arg_string__try_rethrow() {
  p('fixture.dart:504:6 flow_setter_arg_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

class Fxflow_setter_arg_string__try_swallow {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__try_swallow? next;
  String get v {
    p('fixture.dart:517:14 Fxflow_setter_arg_string__try_swallow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:521:7 Fxflow_setter_arg_string__try_swallow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:525:8 Fxflow_setter_arg_string__try_swallow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:529:10 Fxflow_setter_arg_string__try_swallow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:533:10 Fxflow_setter_arg_string__try_swallow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:537:10 Fxflow_setter_arg_string__try_swallow.call');
    return a;
  }
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:543:5 ctxTrySETrySwallow');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__try_swallow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_setter_arg_string__try_swallow() {
  p('fixture.dart:560:6 flow_setter_arg_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

class Fxflow_setter_arg_string__try_return {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__try_return? next;
  String get v {
    p('fixture.dart:571:14 Fxflow_setter_arg_string__try_return.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:575:7 Fxflow_setter_arg_string__try_return.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:579:8 Fxflow_setter_arg_string__try_return.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:583:10 Fxflow_setter_arg_string__try_return.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:587:10 Fxflow_setter_arg_string__try_return.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:591:10 Fxflow_setter_arg_string__try_return.call');
    return a;
  }
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:597:5 ctxTrySETryReturn');
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__try_return();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_setter_arg_string__try_return() {
  p('fixture.dart:614:6 flow_setter_arg_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

class Fxflow_setter_arg_string__try_finally {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__try_finally? next;
  String get v {
    p('fixture.dart:627:14 Fxflow_setter_arg_string__try_finally.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:631:7 Fxflow_setter_arg_string__try_finally.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:635:8 Fxflow_setter_arg_string__try_finally.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:639:10 Fxflow_setter_arg_string__try_finally.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:643:10 Fxflow_setter_arg_string__try_finally.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:647:10 Fxflow_setter_arg_string__try_finally.call');
    return a;
  }
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:653:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__try_finally();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_setter_arg_string__try_finally() {
  p('fixture.dart:671:6 flow_setter_arg_string__try_finally');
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
    p('fixture.dart:684:14 Fxctrl_2__try_rethrow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:688:7 Fxctrl_2__try_rethrow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:692:8 Fxctrl_2__try_rethrow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:696:10 Fxctrl_2__try_rethrow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:700:10 Fxctrl_2__try_rethrow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:704:10 Fxctrl_2__try_rethrow.call');
    return a;
  }
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:710:6 ctxTrySCTryRethrow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_rethrow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:727:6 ctrl_2__try_rethrow');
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
    p('fixture.dart:740:14 Fxctrl_2__try_swallow.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:744:7 Fxctrl_2__try_swallow.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:748:8 Fxctrl_2__try_swallow.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:752:10 Fxctrl_2__try_swallow.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:756:10 Fxctrl_2__try_swallow.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:760:10 Fxctrl_2__try_swallow.call');
    return a;
  }
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:766:5 ctxTrySCTrySwallow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_swallow();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:783:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

class Fxctrl_2__try_return {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__try_return? next;
  String get v {
    p('fixture.dart:794:14 Fxctrl_2__try_return.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:798:7 Fxctrl_2__try_return.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:802:8 Fxctrl_2__try_return.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:806:10 Fxctrl_2__try_return.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:810:10 Fxctrl_2__try_return.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:814:10 Fxctrl_2__try_return.call');
    return a;
  }
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:820:5 ctxTrySCTryReturn');
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_return();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:837:6 ctrl_2__try_return');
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
    p('fixture.dart:850:14 Fxctrl_2__try_finally.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:854:7 Fxctrl_2__try_finally.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:858:8 Fxctrl_2__try_finally.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:862:10 Fxctrl_2__try_finally.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:866:10 Fxctrl_2__try_finally.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:870:10 Fxctrl_2__try_finally.call');
    return a;
  }
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:876:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__try_finally();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:894:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__try_rethrow': flow_setter_arg__try_rethrow, 'flow_setter_arg__try_swallow': flow_setter_arg__try_swallow, 'flow_setter_arg__try_return': flow_setter_arg__try_return, 'flow_setter_arg__try_finally': flow_setter_arg__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_setter_arg_string__try_rethrow': flow_setter_arg_string__try_rethrow, 'flow_setter_arg_string__try_swallow': flow_setter_arg_string__try_swallow, 'flow_setter_arg_string__try_return': flow_setter_arg_string__try_return, 'flow_setter_arg_string__try_finally': flow_setter_arg_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
