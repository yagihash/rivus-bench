import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_setter_arg__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_setter_arg__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_setter_arg__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_setter_arg__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_setter_arg__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_setter_arg__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_setter_arg__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:44:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

void flow_setter_arg__call() {
  p('fixture.dart:56:6 flow_setter_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_setter_arg__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__generic? next;
  int get v {
    p('fixture.dart:67:11 Fxflow_setter_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:71:7 Fxflow_setter_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:75:8 Fxflow_setter_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:79:7 Fxflow_setter_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:83:7 Fxflow_setter_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:87:7 Fxflow_setter_arg__generic.call');
    return a;
  }
}

void flow_setter_arg__generic() {
  p('fixture.dart:93:6 flow_setter_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:99:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_setter_arg__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__file? next;
  int get v {
    p('fixture.dart:117:11 Fxflow_setter_arg__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:121:7 Fxflow_setter_arg__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:125:8 Fxflow_setter_arg__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:129:7 Fxflow_setter_arg__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:133:7 Fxflow_setter_arg__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:137:7 Fxflow_setter_arg__file.call');
    return a;
  }
}

void flow_setter_arg__file() {
  p('fixture.dart:143:6 flow_setter_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_setter_arg__pkg() {
  p('fixture.dart:149:6 flow_setter_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_setter_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__closure? next;
  int get v {
    p('fixture.dart:160:11 Fxflow_setter_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:164:7 Fxflow_setter_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:168:8 Fxflow_setter_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:172:7 Fxflow_setter_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:176:7 Fxflow_setter_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:180:7 Fxflow_setter_arg__closure.call');
    return a;
  }
}

void flow_setter_arg__closure() {
  p('fixture.dart:186:6 flow_setter_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:189:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  };
  ctxCl();
}

class Fxflow_setter_arg__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__iface? next;
  int get v {
    p('fixture.dart:208:11 Fxflow_setter_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:212:7 Fxflow_setter_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:216:8 Fxflow_setter_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:220:7 Fxflow_setter_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:224:7 Fxflow_setter_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:228:7 Fxflow_setter_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:239:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

void flow_setter_arg__iface() {
  p('fixture.dart:252:6 flow_setter_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_setter_arg__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__field? next;
  int get v {
    p('fixture.dart:264:11 Fxflow_setter_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:268:7 Fxflow_setter_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:272:8 Fxflow_setter_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:276:7 Fxflow_setter_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:280:7 Fxflow_setter_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:284:7 Fxflow_setter_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_setter_arg__field() {
  p('fixture.dart:294:6 flow_setter_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__field();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_setter_arg__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__elem? next;
  int get v {
    p('fixture.dart:315:11 Fxflow_setter_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:319:7 Fxflow_setter_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:323:8 Fxflow_setter_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:327:7 Fxflow_setter_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:331:7 Fxflow_setter_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:335:7 Fxflow_setter_arg__elem.call');
    return a;
  }
}

void flow_setter_arg__elem() {
  p('fixture.dart:341:6 flow_setter_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:361:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:365:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:369:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:373:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:377:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:381:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:387:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:399:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:410:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:414:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:418:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:422:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:426:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:430:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:436:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:442:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:460:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:464:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:468:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:472:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:476:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:480:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:486:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:492:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:503:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:507:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:511:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:515:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:519:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:523:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:529:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:532:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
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
    p('fixture.dart:551:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:555:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:559:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:563:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:567:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:571:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:582:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:595:6 ctrl_1__iface');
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
    p('fixture.dart:607:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:611:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:615:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:619:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:623:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:627:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:637:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__field();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:658:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:662:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:666:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:670:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:674:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:678:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:684:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_setter_arg_string__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__call? next;
  String get v {
    p('fixture.dart:704:14 Fxflow_setter_arg_string__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:708:7 Fxflow_setter_arg_string__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:712:8 Fxflow_setter_arg_string__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:716:10 Fxflow_setter_arg_string__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:720:10 Fxflow_setter_arg_string__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:724:10 Fxflow_setter_arg_string__call.call');
    return a;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:730:6 ctxCallSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

void flow_setter_arg_string__call() {
  p('fixture.dart:742:6 flow_setter_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fxflow_setter_arg_string__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__generic? next;
  String get v {
    p('fixture.dart:753:14 Fxflow_setter_arg_string__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:757:7 Fxflow_setter_arg_string__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:761:8 Fxflow_setter_arg_string__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:765:10 Fxflow_setter_arg_string__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:769:10 Fxflow_setter_arg_string__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:773:10 Fxflow_setter_arg_string__generic.call');
    return a;
  }
}

void flow_setter_arg_string__generic() {
  p('fixture.dart:779:6 flow_setter_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:785:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxflow_setter_arg_string__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__file? next;
  String get v {
    p('fixture.dart:803:14 Fxflow_setter_arg_string__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:807:7 Fxflow_setter_arg_string__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:811:8 Fxflow_setter_arg_string__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:815:10 Fxflow_setter_arg_string__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:819:10 Fxflow_setter_arg_string__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:823:10 Fxflow_setter_arg_string__file.call');
    return a;
  }
}

void flow_setter_arg_string__file() {
  p('fixture.dart:829:6 flow_setter_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_setter_arg_string__pkg() {
  p('fixture.dart:835:6 flow_setter_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fxflow_setter_arg_string__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__closure? next;
  String get v {
    p('fixture.dart:846:14 Fxflow_setter_arg_string__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:850:7 Fxflow_setter_arg_string__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:854:8 Fxflow_setter_arg_string__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:858:10 Fxflow_setter_arg_string__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:862:10 Fxflow_setter_arg_string__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:866:10 Fxflow_setter_arg_string__closure.call');
    return a;
  }
}

void flow_setter_arg_string__closure() {
  p('fixture.dart:872:6 flow_setter_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:875:17 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  };
  ctxCl();
}

class Fxflow_setter_arg_string__iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__iface? next;
  String get v {
    p('fixture.dart:894:14 Fxflow_setter_arg_string__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:898:7 Fxflow_setter_arg_string__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:902:8 Fxflow_setter_arg_string__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:906:10 Fxflow_setter_arg_string__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:910:10 Fxflow_setter_arg_string__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:914:10 Fxflow_setter_arg_string__iface.call');
    return a;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:925:8 CtxImplSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

void flow_setter_arg_string__iface() {
  p('fixture.dart:938:6 flow_setter_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fxflow_setter_arg_string__field {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__field? next;
  String get v {
    p('fixture.dart:950:14 Fxflow_setter_arg_string__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:954:7 Fxflow_setter_arg_string__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:958:8 Fxflow_setter_arg_string__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:962:10 Fxflow_setter_arg_string__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:966:10 Fxflow_setter_arg_string__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:970:10 Fxflow_setter_arg_string__field.call');
    return a;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_setter_arg_string__field() {
  p('fixture.dart:980:6 flow_setter_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__field();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxflow_setter_arg_string__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__elem? next;
  String get v {
    p('fixture.dart:1001:14 Fxflow_setter_arg_string__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1005:7 Fxflow_setter_arg_string__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1009:8 Fxflow_setter_arg_string__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1013:10 Fxflow_setter_arg_string__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1017:10 Fxflow_setter_arg_string__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1021:10 Fxflow_setter_arg_string__elem.call');
    return a;
  }
}

void flow_setter_arg_string__elem() {
  p('fixture.dart:1027:6 flow_setter_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxctrl_2__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call? next;
  String get v {
    p('fixture.dart:1047:14 Fxctrl_2__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1051:7 Fxctrl_2__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1055:8 Fxctrl_2__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1059:10 Fxctrl_2__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1063:10 Fxctrl_2__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1067:10 Fxctrl_2__call.call');
    return a;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:1073:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:1085:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fxctrl_2__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic? next;
  String get v {
    p('fixture.dart:1096:14 Fxctrl_2__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1100:7 Fxctrl_2__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1104:8 Fxctrl_2__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1108:10 Fxctrl_2__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1112:10 Fxctrl_2__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1116:10 Fxctrl_2__generic.call');
    return a;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:1122:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:1128:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxctrl_2__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__file? next;
  String get v {
    p('fixture.dart:1146:14 Fxctrl_2__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1150:7 Fxctrl_2__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1154:8 Fxctrl_2__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1158:10 Fxctrl_2__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1162:10 Fxctrl_2__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1166:10 Fxctrl_2__file.call');
    return a;
  }
}

void ctrl_2__file() {
  p('fixture.dart:1172:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:1178:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fxctrl_2__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure? next;
  String get v {
    p('fixture.dart:1189:14 Fxctrl_2__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1193:7 Fxctrl_2__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1197:8 Fxctrl_2__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1201:10 Fxctrl_2__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1205:10 Fxctrl_2__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1209:10 Fxctrl_2__closure.call');
    return a;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:1215:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1218:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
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
    p('fixture.dart:1237:14 Fxctrl_2__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1241:7 Fxctrl_2__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1245:8 Fxctrl_2__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1249:10 Fxctrl_2__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1253:10 Fxctrl_2__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1257:10 Fxctrl_2__iface.call');
    return a;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1268:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1281:6 ctrl_2__iface');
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
    p('fixture.dart:1293:14 Fxctrl_2__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1297:7 Fxctrl_2__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1301:8 Fxctrl_2__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1305:10 Fxctrl_2__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1309:10 Fxctrl_2__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1313:10 Fxctrl_2__field.call');
    return a;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1323:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__field();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxctrl_2__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__elem? next;
  String get v {
    p('fixture.dart:1344:14 Fxctrl_2__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1348:7 Fxctrl_2__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1352:8 Fxctrl_2__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1356:10 Fxctrl_2__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1360:10 Fxctrl_2__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1364:10 Fxctrl_2__elem.call');
    return a;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1370:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxflow_setter_arg__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__mixin? next;
  int get v {
    p('fixture.dart:1390:11 Fxflow_setter_arg__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1394:7 Fxflow_setter_arg__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1398:8 Fxflow_setter_arg__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1402:7 Fxflow_setter_arg__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1406:7 Fxflow_setter_arg__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1410:7 Fxflow_setter_arg__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1417:8 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__mixin();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_setter_arg__mixin() {
  p('fixture.dart:1432:6 flow_setter_arg__mixin');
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
    p('fixture.dart:1444:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1448:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1452:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1456:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1460:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1464:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1471:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__mixin();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1486:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fxflow_setter_arg_string__mixin {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__mixin? next;
  String get v {
    p('fixture.dart:1498:14 Fxflow_setter_arg_string__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1502:7 Fxflow_setter_arg_string__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1506:8 Fxflow_setter_arg_string__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1510:10 Fxflow_setter_arg_string__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1514:10 Fxflow_setter_arg_string__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1518:10 Fxflow_setter_arg_string__mixin.call');
    return a;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1525:8 CtxMixinSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__mixin();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_setter_arg_string__mixin() {
  p('fixture.dart:1540:6 flow_setter_arg_string__mixin');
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
    p('fixture.dart:1552:14 Fxctrl_2__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1556:7 Fxctrl_2__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1560:8 Fxctrl_2__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1564:10 Fxctrl_2__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1568:10 Fxctrl_2__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1572:10 Fxctrl_2__mixin.call');
    return a;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1579:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__mixin();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1594:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__call': flow_setter_arg__call, 'flow_setter_arg__generic': flow_setter_arg__generic, 'flow_setter_arg__file': flow_setter_arg__file, 'flow_setter_arg__pkg': flow_setter_arg__pkg, 'flow_setter_arg__closure': flow_setter_arg__closure, 'flow_setter_arg__iface': flow_setter_arg__iface, 'flow_setter_arg__field': flow_setter_arg__field, 'flow_setter_arg__elem': flow_setter_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_setter_arg_string__call': flow_setter_arg_string__call, 'flow_setter_arg_string__generic': flow_setter_arg_string__generic, 'flow_setter_arg_string__file': flow_setter_arg_string__file, 'flow_setter_arg_string__pkg': flow_setter_arg_string__pkg, 'flow_setter_arg_string__closure': flow_setter_arg_string__closure, 'flow_setter_arg_string__iface': flow_setter_arg_string__iface, 'flow_setter_arg_string__field': flow_setter_arg_string__field, 'flow_setter_arg_string__elem': flow_setter_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_setter_arg__mixin': flow_setter_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_setter_arg_string__mixin': flow_setter_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
