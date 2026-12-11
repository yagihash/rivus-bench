import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_method_arg__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_method_arg__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_method_arg__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_method_arg__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_method_arg__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_method_arg__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_method_arg__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:44:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void flow_method_arg__call() {
  p('fixture.dart:55:6 flow_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_method_arg__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic? next;
  int get v {
    p('fixture.dart:66:11 Fxflow_method_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:70:7 Fxflow_method_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:74:8 Fxflow_method_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:78:7 Fxflow_method_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:82:7 Fxflow_method_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:86:7 Fxflow_method_arg__generic.call');
    return a;
  }
}

void flow_method_arg__generic() {
  p('fixture.dart:92:6 flow_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:98:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_arg__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__file? next;
  int get v {
    p('fixture.dart:115:11 Fxflow_method_arg__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:119:7 Fxflow_method_arg__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:123:8 Fxflow_method_arg__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:127:7 Fxflow_method_arg__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:131:7 Fxflow_method_arg__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:135:7 Fxflow_method_arg__file.call');
    return a;
  }
}

void flow_method_arg__file() {
  p('fixture.dart:141:6 flow_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_method_arg__pkg() {
  p('fixture.dart:147:6 flow_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_method_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure? next;
  int get v {
    p('fixture.dart:158:11 Fxflow_method_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:162:7 Fxflow_method_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:166:8 Fxflow_method_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:170:7 Fxflow_method_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:174:7 Fxflow_method_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:178:7 Fxflow_method_arg__closure.call');
    return a;
  }
}

void flow_method_arg__closure() {
  p('fixture.dart:184:6 flow_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:187:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_method_arg__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface? next;
  int get v {
    p('fixture.dart:205:11 Fxflow_method_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:209:7 Fxflow_method_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:213:8 Fxflow_method_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:217:7 Fxflow_method_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:221:7 Fxflow_method_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:225:7 Fxflow_method_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:236:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void flow_method_arg__iface() {
  p('fixture.dart:248:6 flow_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_method_arg__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__field? next;
  int get v {
    p('fixture.dart:260:11 Fxflow_method_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:264:7 Fxflow_method_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:268:8 Fxflow_method_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:272:7 Fxflow_method_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:276:7 Fxflow_method_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:280:7 Fxflow_method_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_method_arg__field() {
  p('fixture.dart:290:6 flow_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__field();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_arg__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__elem? next;
  int get v {
    p('fixture.dart:310:11 Fxflow_method_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:314:7 Fxflow_method_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:318:8 Fxflow_method_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:322:7 Fxflow_method_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:326:7 Fxflow_method_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:330:7 Fxflow_method_arg__elem.call');
    return a;
  }
}

void flow_method_arg__elem() {
  p('fixture.dart:336:6 flow_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__elem();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:355:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:359:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:363:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:367:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:371:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:375:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:381:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:392:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:403:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:407:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:411:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:415:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:419:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:423:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:429:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:435:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:452:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:456:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:460:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:464:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:468:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:472:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:478:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:484:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:495:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:499:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:503:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:507:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:511:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:515:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:521:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:524:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxCl();
}

class Fxctrl_1__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface? next;
  int get v {
    p('fixture.dart:542:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:546:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:550:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:554:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:558:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:562:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:573:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:585:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fxctrl_1__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field? next;
  int get v {
    p('fixture.dart:597:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:601:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:605:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:609:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:613:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:617:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:627:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__field();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:647:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:651:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:655:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:659:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:663:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:667:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:673:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_arg_string__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__call? next;
  String get v {
    p('fixture.dart:692:14 Fxflow_method_arg_string__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:696:7 Fxflow_method_arg_string__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:700:8 Fxflow_method_arg_string__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:704:10 Fxflow_method_arg_string__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:708:10 Fxflow_method_arg_string__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:712:10 Fxflow_method_arg_string__call.call');
    return a;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:718:6 ctxCallSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void flow_method_arg_string__call() {
  p('fixture.dart:729:6 flow_method_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fxflow_method_arg_string__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__generic? next;
  String get v {
    p('fixture.dart:740:14 Fxflow_method_arg_string__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:744:7 Fxflow_method_arg_string__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:748:8 Fxflow_method_arg_string__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:752:10 Fxflow_method_arg_string__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:756:10 Fxflow_method_arg_string__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:760:10 Fxflow_method_arg_string__generic.call');
    return a;
  }
}

void flow_method_arg_string__generic() {
  p('fixture.dart:766:6 flow_method_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:772:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxflow_method_arg_string__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__file? next;
  String get v {
    p('fixture.dart:789:14 Fxflow_method_arg_string__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:793:7 Fxflow_method_arg_string__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:797:8 Fxflow_method_arg_string__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:801:10 Fxflow_method_arg_string__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:805:10 Fxflow_method_arg_string__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:809:10 Fxflow_method_arg_string__file.call');
    return a;
  }
}

void flow_method_arg_string__file() {
  p('fixture.dart:815:6 flow_method_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_method_arg_string__pkg() {
  p('fixture.dart:821:6 flow_method_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fxflow_method_arg_string__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__closure? next;
  String get v {
    p('fixture.dart:832:14 Fxflow_method_arg_string__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:836:7 Fxflow_method_arg_string__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:840:8 Fxflow_method_arg_string__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:844:10 Fxflow_method_arg_string__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:848:10 Fxflow_method_arg_string__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:852:10 Fxflow_method_arg_string__closure.call');
    return a;
  }
}

void flow_method_arg_string__closure() {
  p('fixture.dart:858:6 flow_method_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:861:17 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxCl();
}

class Fxflow_method_arg_string__iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__iface? next;
  String get v {
    p('fixture.dart:879:14 Fxflow_method_arg_string__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:883:7 Fxflow_method_arg_string__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:887:8 Fxflow_method_arg_string__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:891:10 Fxflow_method_arg_string__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:895:10 Fxflow_method_arg_string__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:899:10 Fxflow_method_arg_string__iface.call');
    return a;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:910:8 CtxImplSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void flow_method_arg_string__iface() {
  p('fixture.dart:922:6 flow_method_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fxflow_method_arg_string__field {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__field? next;
  String get v {
    p('fixture.dart:934:14 Fxflow_method_arg_string__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:938:7 Fxflow_method_arg_string__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:942:8 Fxflow_method_arg_string__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:946:10 Fxflow_method_arg_string__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:950:10 Fxflow_method_arg_string__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:954:10 Fxflow_method_arg_string__field.call');
    return a;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_method_arg_string__field() {
  p('fixture.dart:964:6 flow_method_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__field();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxflow_method_arg_string__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__elem? next;
  String get v {
    p('fixture.dart:984:14 Fxflow_method_arg_string__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:988:7 Fxflow_method_arg_string__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:992:8 Fxflow_method_arg_string__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:996:10 Fxflow_method_arg_string__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1000:10 Fxflow_method_arg_string__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1004:10 Fxflow_method_arg_string__elem.call');
    return a;
  }
}

void flow_method_arg_string__elem() {
  p('fixture.dart:1010:6 flow_method_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__elem();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxctrl_2__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call? next;
  String get v {
    p('fixture.dart:1029:14 Fxctrl_2__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1033:7 Fxctrl_2__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1037:8 Fxctrl_2__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1041:10 Fxctrl_2__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1045:10 Fxctrl_2__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1049:10 Fxctrl_2__call.call');
    return a;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:1055:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:1066:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fxctrl_2__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic? next;
  String get v {
    p('fixture.dart:1077:14 Fxctrl_2__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1081:7 Fxctrl_2__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1085:8 Fxctrl_2__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1089:10 Fxctrl_2__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1093:10 Fxctrl_2__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1097:10 Fxctrl_2__generic.call');
    return a;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:1103:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:1109:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxctrl_2__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__file? next;
  String get v {
    p('fixture.dart:1126:14 Fxctrl_2__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1130:7 Fxctrl_2__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1134:8 Fxctrl_2__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1138:10 Fxctrl_2__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1142:10 Fxctrl_2__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1146:10 Fxctrl_2__file.call');
    return a;
  }
}

void ctrl_2__file() {
  p('fixture.dart:1152:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:1158:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fxctrl_2__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure? next;
  String get v {
    p('fixture.dart:1169:14 Fxctrl_2__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1173:7 Fxctrl_2__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1177:8 Fxctrl_2__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1181:10 Fxctrl_2__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1185:10 Fxctrl_2__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1189:10 Fxctrl_2__closure.call');
    return a;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:1195:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1198:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxCl();
}

class Fxctrl_2__iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__iface? next;
  String get v {
    p('fixture.dart:1216:14 Fxctrl_2__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1220:7 Fxctrl_2__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1224:8 Fxctrl_2__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1228:10 Fxctrl_2__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1232:10 Fxctrl_2__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1236:10 Fxctrl_2__iface.call');
    return a;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1247:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1259:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Fxctrl_2__field {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__field? next;
  String get v {
    p('fixture.dart:1271:14 Fxctrl_2__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1275:7 Fxctrl_2__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1279:8 Fxctrl_2__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1283:10 Fxctrl_2__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1287:10 Fxctrl_2__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1291:10 Fxctrl_2__field.call');
    return a;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1301:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__field();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxctrl_2__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__elem? next;
  String get v {
    p('fixture.dart:1321:14 Fxctrl_2__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1325:7 Fxctrl_2__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1329:8 Fxctrl_2__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1333:10 Fxctrl_2__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1337:10 Fxctrl_2__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1341:10 Fxctrl_2__elem.call');
    return a;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1347:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__elem();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxflow_method_arg__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__mixin? next;
  int get v {
    p('fixture.dart:1366:11 Fxflow_method_arg__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1370:7 Fxflow_method_arg__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1374:8 Fxflow_method_arg__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1378:7 Fxflow_method_arg__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1382:7 Fxflow_method_arg__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1386:7 Fxflow_method_arg__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1393:8 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__mixin();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_method_arg__mixin() {
  p('fixture.dart:1407:6 flow_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Fxctrl_1__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__mixin? next;
  int get v {
    p('fixture.dart:1419:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1423:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1427:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1431:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1435:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1439:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1446:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__mixin();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1460:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fxflow_method_arg_string__mixin {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__mixin? next;
  String get v {
    p('fixture.dart:1472:14 Fxflow_method_arg_string__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1476:7 Fxflow_method_arg_string__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1480:8 Fxflow_method_arg_string__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1484:10 Fxflow_method_arg_string__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1488:10 Fxflow_method_arg_string__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1492:10 Fxflow_method_arg_string__mixin.call');
    return a;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1499:8 CtxMixinSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__mixin();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_method_arg_string__mixin() {
  p('fixture.dart:1513:6 flow_method_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Fxctrl_2__mixin {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__mixin? next;
  String get v {
    p('fixture.dart:1525:14 Fxctrl_2__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1529:7 Fxctrl_2__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1533:8 Fxctrl_2__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1537:10 Fxctrl_2__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1541:10 Fxctrl_2__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1545:10 Fxctrl_2__mixin.call');
    return a;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1552:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__mixin();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1566:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__call': flow_method_arg__call, 'flow_method_arg__generic': flow_method_arg__generic, 'flow_method_arg__file': flow_method_arg__file, 'flow_method_arg__pkg': flow_method_arg__pkg, 'flow_method_arg__closure': flow_method_arg__closure, 'flow_method_arg__iface': flow_method_arg__iface, 'flow_method_arg__field': flow_method_arg__field, 'flow_method_arg__elem': flow_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_method_arg_string__call': flow_method_arg_string__call, 'flow_method_arg_string__generic': flow_method_arg_string__generic, 'flow_method_arg_string__file': flow_method_arg_string__file, 'flow_method_arg_string__pkg': flow_method_arg_string__pkg, 'flow_method_arg_string__closure': flow_method_arg_string__closure, 'flow_method_arg_string__iface': flow_method_arg_string__iface, 'flow_method_arg_string__field': flow_method_arg_string__field, 'flow_method_arg_string__elem': flow_method_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_method_arg__mixin': flow_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_method_arg_string__mixin': flow_method_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
