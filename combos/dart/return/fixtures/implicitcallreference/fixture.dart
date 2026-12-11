import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_call_through_ref__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_call_through_ref__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_call_through_ref__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_call_through_ref__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_call_through_ref__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_call_through_ref__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_call_through_ref__call.call');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:44:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__call();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

void flow_call_through_ref__call() {
  p('fixture.dart:54:6 flow_call_through_ref__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_call_through_ref__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__generic? next;
  int get v {
    p('fixture.dart:66:11 Fxflow_call_through_ref__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:70:7 Fxflow_call_through_ref__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:74:8 Fxflow_call_through_ref__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:78:7 Fxflow_call_through_ref__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:82:7 Fxflow_call_through_ref__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:86:7 Fxflow_call_through_ref__generic.call');
    return a;
  }
}

void flow_call_through_ref__generic() {
  p('fixture.dart:92:6 flow_call_through_ref__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:99:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__generic();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

class Fxflow_call_through_ref__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__file? next;
  int get v {
    p('fixture.dart:115:11 Fxflow_call_through_ref__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:119:7 Fxflow_call_through_ref__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:123:8 Fxflow_call_through_ref__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:127:7 Fxflow_call_through_ref__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:131:7 Fxflow_call_through_ref__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:135:7 Fxflow_call_through_ref__file.call');
    return a;
  }
}

void flow_call_through_ref__file() {
  p('fixture.dart:141:6 flow_call_through_ref__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_call_through_ref__pkg() {
  p('fixture.dart:148:6 flow_call_through_ref__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fxflow_call_through_ref__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__closure? next;
  int get v {
    p('fixture.dart:160:11 Fxflow_call_through_ref__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:164:7 Fxflow_call_through_ref__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:168:8 Fxflow_call_through_ref__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:172:7 Fxflow_call_through_ref__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:176:7 Fxflow_call_through_ref__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:180:7 Fxflow_call_through_ref__closure.call');
    return a;
  }
}

void flow_call_through_ref__closure() {
  p('fixture.dart:186:6 flow_call_through_ref__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:189:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__closure();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_call_through_ref__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__iface? next;
  int get v {
    p('fixture.dart:207:11 Fxflow_call_through_ref__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:211:7 Fxflow_call_through_ref__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:215:8 Fxflow_call_through_ref__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:219:7 Fxflow_call_through_ref__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:223:7 Fxflow_call_through_ref__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:227:7 Fxflow_call_through_ref__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:238:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__iface();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

void flow_call_through_ref__iface() {
  p('fixture.dart:249:6 flow_call_through_ref__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_call_through_ref__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__field? next;
  int get v {
    p('fixture.dart:262:11 Fxflow_call_through_ref__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:266:7 Fxflow_call_through_ref__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:270:8 Fxflow_call_through_ref__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:274:7 Fxflow_call_through_ref__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:278:7 Fxflow_call_through_ref__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:282:7 Fxflow_call_through_ref__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:291:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__field();
    final int Function(int) f = o;
    final r = f(a);
    this.f = r;
  }
}

void flow_call_through_ref__field() {
  p('fixture.dart:302:6 flow_call_through_ref__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_call_through_ref__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__elem? next;
  int get v {
    p('fixture.dart:316:11 Fxflow_call_through_ref__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:320:7 Fxflow_call_through_ref__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:324:8 Fxflow_call_through_ref__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:328:7 Fxflow_call_through_ref__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:332:7 Fxflow_call_through_ref__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:336:7 Fxflow_call_through_ref__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:342:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__elem();
  final int Function(int) f = o;
  final r = f(a);
  return <int>[r];
}

void flow_call_through_ref__elem() {
  p('fixture.dart:352:6 flow_call_through_ref__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:365:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:369:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:373:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:377:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:381:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:385:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:391:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:401:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:413:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:417:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:421:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:425:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:429:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:433:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:439:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:446:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:462:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:466:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:470:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:474:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:478:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:482:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:488:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:495:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:507:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:511:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:515:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:519:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:523:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:527:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:533:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:536:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface? next;
  int get v {
    p('fixture.dart:554:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:558:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:562:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:566:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:570:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:574:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:585:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:596:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field? next;
  int get v {
    p('fixture.dart:609:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:613:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:617:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:621:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:625:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:629:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:638:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__field();
    final int Function(int) f = o;
    final r = f(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:649:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:663:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:667:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:671:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:675:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:679:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:683:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:689:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final int Function(int) f = o;
  final r = f(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:699:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_call_through_ref__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__mixin? next;
  int get v {
    p('fixture.dart:712:11 Fxflow_call_through_ref__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:716:7 Fxflow_call_through_ref__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:720:8 Fxflow_call_through_ref__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:724:7 Fxflow_call_through_ref__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:728:7 Fxflow_call_through_ref__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:732:7 Fxflow_call_through_ref__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:739:7 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__mixin();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_call_through_ref__mixin() {
  p('fixture.dart:752:6 flow_call_through_ref__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__mixin? next;
  int get v {
    p('fixture.dart:765:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:769:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:773:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:777:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:781:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:785:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:792:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__mixin();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:805:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref__call': flow_call_through_ref__call, 'flow_call_through_ref__generic': flow_call_through_ref__generic, 'flow_call_through_ref__file': flow_call_through_ref__file, 'flow_call_through_ref__pkg': flow_call_through_ref__pkg, 'flow_call_through_ref__closure': flow_call_through_ref__closure, 'flow_call_through_ref__iface': flow_call_through_ref__iface, 'flow_call_through_ref__field': flow_call_through_ref__field, 'flow_call_through_ref__elem': flow_call_through_ref__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_call_through_ref__mixin': flow_call_through_ref__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
