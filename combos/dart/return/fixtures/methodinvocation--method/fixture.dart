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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:44:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void flow_method_arg__call() {
  p('fixture.dart:55:6 flow_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic? next;
  int get v {
    p('fixture.dart:67:11 Fxflow_method_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:71:7 Fxflow_method_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:75:8 Fxflow_method_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:79:7 Fxflow_method_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:83:7 Fxflow_method_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:87:7 Fxflow_method_arg__generic.call');
    return a;
  }
}

void flow_method_arg__generic() {
  p('fixture.dart:93:6 flow_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:100:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

class Fxflow_method_arg__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__file? next;
  int get v {
    p('fixture.dart:117:11 Fxflow_method_arg__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:121:7 Fxflow_method_arg__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:125:8 Fxflow_method_arg__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:129:7 Fxflow_method_arg__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:133:7 Fxflow_method_arg__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:137:7 Fxflow_method_arg__file.call');
    return a;
  }
}

void flow_method_arg__file() {
  p('fixture.dart:143:6 flow_method_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_method_arg__pkg() {
  p('fixture.dart:150:6 flow_method_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure? next;
  int get v {
    p('fixture.dart:162:11 Fxflow_method_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:166:7 Fxflow_method_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:170:8 Fxflow_method_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:174:7 Fxflow_method_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:178:7 Fxflow_method_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:182:7 Fxflow_method_arg__closure.call');
    return a;
  }
}

void flow_method_arg__closure() {
  p('fixture.dart:188:6 flow_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:191:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__closure();
    o.f = b;
    final r = o.addf(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_method_arg__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface? next;
  int get v {
    p('fixture.dart:210:11 Fxflow_method_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:214:7 Fxflow_method_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:218:8 Fxflow_method_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:222:7 Fxflow_method_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:226:7 Fxflow_method_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:230:7 Fxflow_method_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:241:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

void flow_method_arg__iface() {
  p('fixture.dart:253:6 flow_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_method_arg__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__field? next;
  int get v {
    p('fixture.dart:266:11 Fxflow_method_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:270:7 Fxflow_method_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:274:8 Fxflow_method_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:278:7 Fxflow_method_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:282:7 Fxflow_method_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:286:7 Fxflow_method_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:295:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__field();
    o.f = b;
    final r = o.addf(a);
    this.f = r;
  }
}

void flow_method_arg__field() {
  p('fixture.dart:307:6 flow_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_method_arg__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__elem? next;
  int get v {
    p('fixture.dart:321:11 Fxflow_method_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:325:7 Fxflow_method_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:329:8 Fxflow_method_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:333:7 Fxflow_method_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:337:7 Fxflow_method_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:341:7 Fxflow_method_arg__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:347:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__elem();
  o.f = b;
  final r = o.addf(a);
  return <int>[r];
}

void flow_method_arg__elem() {
  p('fixture.dart:358:6 flow_method_arg__elem');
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
    p('fixture.dart:371:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:375:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:379:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:383:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:387:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:391:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:397:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:408:6 ctrl_1__call');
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
    p('fixture.dart:420:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:424:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:428:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:432:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:436:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:440:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:446:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:453:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:470:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:474:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:478:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:482:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:486:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:490:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:496:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:503:6 ctrl_1__pkg');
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
    p('fixture.dart:515:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:519:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:523:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:527:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:531:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:535:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:541:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:544:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure();
    o.f = b;
    final r = o.addf(a);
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
    p('fixture.dart:563:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:567:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:571:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:575:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:579:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:583:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:594:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:606:6 ctrl_1__iface');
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
    p('fixture.dart:619:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:623:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:627:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:631:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:635:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:639:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:648:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__field();
    o.f = b;
    final r = o.addf(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:660:6 ctrl_1__field');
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
    p('fixture.dart:674:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:678:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:682:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:686:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:690:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:694:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:700:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.f = b;
  final r = o.addf(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:711:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_method_arg__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__mixin? next;
  int get v {
    p('fixture.dart:724:11 Fxflow_method_arg__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:728:7 Fxflow_method_arg__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:732:8 Fxflow_method_arg__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:736:7 Fxflow_method_arg__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:740:7 Fxflow_method_arg__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:744:7 Fxflow_method_arg__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:751:7 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__mixin();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_method_arg__mixin() {
  p('fixture.dart:765:6 flow_method_arg__mixin');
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
    p('fixture.dart:778:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:782:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:786:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:790:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:794:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:798:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:805:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__mixin();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:819:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__call': flow_method_arg__call, 'flow_method_arg__generic': flow_method_arg__generic, 'flow_method_arg__file': flow_method_arg__file, 'flow_method_arg__pkg': flow_method_arg__pkg, 'flow_method_arg__closure': flow_method_arg__closure, 'flow_method_arg__iface': flow_method_arg__iface, 'flow_method_arg__field': flow_method_arg__field, 'flow_method_arg__elem': flow_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_method_arg__mixin': flow_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
