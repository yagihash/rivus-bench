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

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__call': flow_setter_arg__call, 'flow_setter_arg__generic': flow_setter_arg__generic, 'flow_setter_arg__file': flow_setter_arg__file, 'flow_setter_arg__pkg': flow_setter_arg__pkg, 'flow_setter_arg__closure': flow_setter_arg__closure, 'flow_setter_arg__iface': flow_setter_arg__iface, 'flow_setter_arg__field': flow_setter_arg__field, 'flow_setter_arg__elem': flow_setter_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
