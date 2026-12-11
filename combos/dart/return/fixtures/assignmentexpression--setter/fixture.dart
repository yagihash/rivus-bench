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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:44:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

void flow_setter_arg__call() {
  p('fixture.dart:56:6 flow_setter_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_setter_arg__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__generic? next;
  int get v {
    p('fixture.dart:68:11 Fxflow_setter_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:72:7 Fxflow_setter_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:76:8 Fxflow_setter_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:80:7 Fxflow_setter_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:84:7 Fxflow_setter_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:88:7 Fxflow_setter_arg__generic.call');
    return a;
  }
}

void flow_setter_arg__generic() {
  p('fixture.dart:94:6 flow_setter_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:101:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

class Fxflow_setter_arg__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__file? next;
  int get v {
    p('fixture.dart:119:11 Fxflow_setter_arg__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:123:7 Fxflow_setter_arg__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:127:8 Fxflow_setter_arg__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:131:7 Fxflow_setter_arg__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:135:7 Fxflow_setter_arg__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:139:7 Fxflow_setter_arg__file.call');
    return a;
  }
}

void flow_setter_arg__file() {
  p('fixture.dart:145:6 flow_setter_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_setter_arg__pkg() {
  p('fixture.dart:152:6 flow_setter_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fxflow_setter_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__closure? next;
  int get v {
    p('fixture.dart:164:11 Fxflow_setter_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:168:7 Fxflow_setter_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:172:8 Fxflow_setter_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:176:7 Fxflow_setter_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:180:7 Fxflow_setter_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:184:7 Fxflow_setter_arg__closure.call');
    return a;
  }
}

void flow_setter_arg__closure() {
  p('fixture.dart:190:6 flow_setter_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:193:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_setter_arg__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__iface? next;
  int get v {
    p('fixture.dart:213:11 Fxflow_setter_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:217:7 Fxflow_setter_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:221:8 Fxflow_setter_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:225:7 Fxflow_setter_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:229:7 Fxflow_setter_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:233:7 Fxflow_setter_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:244:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

void flow_setter_arg__iface() {
  p('fixture.dart:257:6 flow_setter_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_setter_arg__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__field? next;
  int get v {
    p('fixture.dart:270:11 Fxflow_setter_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:274:7 Fxflow_setter_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:278:8 Fxflow_setter_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:282:7 Fxflow_setter_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:286:7 Fxflow_setter_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:290:7 Fxflow_setter_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:299:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__field();
    o.v = a;
    o.v += b;
    final r = o.v;
    this.f = r;
  }
}

void flow_setter_arg__field() {
  p('fixture.dart:312:6 flow_setter_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_setter_arg__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__elem? next;
  int get v {
    p('fixture.dart:326:11 Fxflow_setter_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:330:7 Fxflow_setter_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:334:8 Fxflow_setter_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:338:7 Fxflow_setter_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:342:7 Fxflow_setter_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:346:7 Fxflow_setter_arg__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:352:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  return <int>[r];
}

void flow_setter_arg__elem() {
  p('fixture.dart:364:6 flow_setter_arg__elem');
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
    p('fixture.dart:377:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:381:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:385:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:389:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:393:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:397:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:403:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:415:6 ctrl_1__call');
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
    p('fixture.dart:427:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:431:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:435:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:439:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:443:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:447:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:453:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:460:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:478:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:482:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:486:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:490:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:494:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:498:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:504:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:511:6 ctrl_1__pkg');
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
    p('fixture.dart:523:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:527:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:531:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:535:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:539:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:543:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:549:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:552:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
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
    p('fixture.dart:572:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:576:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:580:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:584:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:588:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:592:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:603:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:616:6 ctrl_1__iface');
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
    p('fixture.dart:629:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:633:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:637:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:641:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:645:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:649:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:658:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__field();
    o.v = a;
    o.v += b;
    final r = o.v;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:671:6 ctrl_1__field');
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
    p('fixture.dart:685:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:689:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:693:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:697:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:701:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:705:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:711:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:723:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_setter_arg__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__mixin? next;
  int get v {
    p('fixture.dart:736:11 Fxflow_setter_arg__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:740:7 Fxflow_setter_arg__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:744:8 Fxflow_setter_arg__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:748:7 Fxflow_setter_arg__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:752:7 Fxflow_setter_arg__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:756:7 Fxflow_setter_arg__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:763:7 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__mixin();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_setter_arg__mixin() {
  p('fixture.dart:778:6 flow_setter_arg__mixin');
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
    p('fixture.dart:791:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:795:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:799:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:803:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:807:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:811:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:818:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__mixin();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:833:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__call': flow_setter_arg__call, 'flow_setter_arg__generic': flow_setter_arg__generic, 'flow_setter_arg__file': flow_setter_arg__file, 'flow_setter_arg__pkg': flow_setter_arg__pkg, 'flow_setter_arg__closure': flow_setter_arg__closure, 'flow_setter_arg__iface': flow_setter_arg__iface, 'flow_setter_arg__field': flow_setter_arg__field, 'flow_setter_arg__elem': flow_setter_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_setter_arg__mixin': flow_setter_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
