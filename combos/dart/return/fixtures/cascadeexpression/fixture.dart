import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_section_field__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_section_field__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_section_field__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_section_field__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_section_field__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_section_field__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_section_field__call.call');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:44:5 ctxCallE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__call()
    ..f = a
    ..v = b;
  final Fxflow_section_field__call? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

void flow_section_field__call() {
  p('fixture.dart:60:6 flow_section_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_section_field__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__generic? next;
  int get v {
    p('fixture.dart:72:11 Fxflow_section_field__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:76:7 Fxflow_section_field__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:80:8 Fxflow_section_field__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:84:7 Fxflow_section_field__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:88:7 Fxflow_section_field__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:92:7 Fxflow_section_field__generic.call');
    return a;
  }
}

void flow_section_field__generic() {
  p('fixture.dart:98:6 flow_section_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:105:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__generic()
    ..f = a
    ..v = b;
  final Fxflow_section_field__generic? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

class Fxflow_section_field__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__file? next;
  int get v {
    p('fixture.dart:127:11 Fxflow_section_field__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:131:7 Fxflow_section_field__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:135:8 Fxflow_section_field__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:139:7 Fxflow_section_field__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:143:7 Fxflow_section_field__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:147:7 Fxflow_section_field__file.call');
    return a;
  }
}

void flow_section_field__file() {
  p('fixture.dart:153:6 flow_section_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_section_field__pkg() {
  p('fixture.dart:160:6 flow_section_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fxflow_section_field__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__closure? next;
  int get v {
    p('fixture.dart:172:11 Fxflow_section_field__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:176:7 Fxflow_section_field__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:180:8 Fxflow_section_field__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:184:7 Fxflow_section_field__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:188:7 Fxflow_section_field__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:192:7 Fxflow_section_field__closure.call');
    return a;
  }
}

void flow_section_field__closure() {
  p('fixture.dart:198:6 flow_section_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:201:17 func-lit');
    final c = 40;
    final u = 50;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    final o = Fxflow_section_field__closure()
      ..f = a
      ..v = b;
    final Fxflow_section_field__closure? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_section_field__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__iface? next;
  int get v {
    p('fixture.dart:225:11 Fxflow_section_field__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:229:7 Fxflow_section_field__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:233:8 Fxflow_section_field__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:237:7 Fxflow_section_field__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:241:7 Fxflow_section_field__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:245:7 Fxflow_section_field__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:256:7 CtxImplE.run');
    final c = 40;
    final u = 50;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    final o = Fxflow_section_field__iface()
      ..f = a
      ..v = b;
    final Fxflow_section_field__iface? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

void flow_section_field__iface() {
  p('fixture.dart:273:6 flow_section_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_section_field__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__field? next;
  int get v {
    p('fixture.dart:286:11 Fxflow_section_field__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:290:7 Fxflow_section_field__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:294:8 Fxflow_section_field__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:298:7 Fxflow_section_field__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:302:7 Fxflow_section_field__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:306:7 Fxflow_section_field__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:315:8 CtxBoxE.run');
    final c = 40;
    final u = 50;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    final o = Fxflow_section_field__field()
      ..f = a
      ..v = b;
    final Fxflow_section_field__field? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    this.f = r;
  }
}

void flow_section_field__field() {
  p('fixture.dart:332:6 flow_section_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_section_field__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__elem? next;
  int get v {
    p('fixture.dart:346:11 Fxflow_section_field__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:350:7 Fxflow_section_field__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:354:8 Fxflow_section_field__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:358:7 Fxflow_section_field__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:362:7 Fxflow_section_field__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:366:7 Fxflow_section_field__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:372:11 ctxElemE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__elem()
    ..f = a
    ..v = b;
  final Fxflow_section_field__elem? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return <int>[r];
}

void flow_section_field__elem() {
  p('fixture.dart:388:6 flow_section_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_null_aware_cond__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__call? next;
  int get v {
    p('fixture.dart:401:11 Fxflow_null_aware_cond__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:405:7 Fxflow_null_aware_cond__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:409:8 Fxflow_null_aware_cond__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:413:7 Fxflow_null_aware_cond__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:417:7 Fxflow_null_aware_cond__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:421:7 Fxflow_null_aware_cond__call.call');
    return a;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:427:5 ctxCallI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__call()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__call? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

void flow_null_aware_cond__call() {
  p('fixture.dart:443:6 flow_null_aware_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__generic? next;
  int get v {
    p('fixture.dart:455:11 Fxflow_null_aware_cond__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:459:7 Fxflow_null_aware_cond__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:463:8 Fxflow_null_aware_cond__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:467:7 Fxflow_null_aware_cond__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:471:7 Fxflow_null_aware_cond__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:475:7 Fxflow_null_aware_cond__generic.call');
    return a;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:481:6 flow_null_aware_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:488:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__generic()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__generic? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

class Fxflow_null_aware_cond__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__file? next;
  int get v {
    p('fixture.dart:510:11 Fxflow_null_aware_cond__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:514:7 Fxflow_null_aware_cond__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:518:8 Fxflow_null_aware_cond__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:522:7 Fxflow_null_aware_cond__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:526:7 Fxflow_null_aware_cond__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:530:7 Fxflow_null_aware_cond__file.call');
    return a;
  }
}

void flow_null_aware_cond__file() {
  p('fixture.dart:536:6 flow_null_aware_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_null_aware_cond__pkg() {
  p('fixture.dart:543:6 flow_null_aware_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__closure? next;
  int get v {
    p('fixture.dart:555:11 Fxflow_null_aware_cond__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:559:7 Fxflow_null_aware_cond__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:563:8 Fxflow_null_aware_cond__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:567:7 Fxflow_null_aware_cond__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:571:7 Fxflow_null_aware_cond__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:575:7 Fxflow_null_aware_cond__closure.call');
    return a;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:581:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:584:17 func-lit');
    final c = ctxSrc;
    final u = 50;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxflow_null_aware_cond__closure()
      ..f = a
      ..v = b;
    final Fxflow_null_aware_cond__closure? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_null_aware_cond__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__iface? next;
  int get v {
    p('fixture.dart:608:11 Fxflow_null_aware_cond__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:612:7 Fxflow_null_aware_cond__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:616:8 Fxflow_null_aware_cond__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:620:7 Fxflow_null_aware_cond__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:624:7 Fxflow_null_aware_cond__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:628:7 Fxflow_null_aware_cond__iface.call');
    return a;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:639:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 50;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxflow_null_aware_cond__iface()
      ..f = a
      ..v = b;
    final Fxflow_null_aware_cond__iface? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:656:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_null_aware_cond__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__field? next;
  int get v {
    p('fixture.dart:669:11 Fxflow_null_aware_cond__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:673:7 Fxflow_null_aware_cond__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:677:8 Fxflow_null_aware_cond__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:681:7 Fxflow_null_aware_cond__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:685:7 Fxflow_null_aware_cond__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:689:7 Fxflow_null_aware_cond__field.call');
    return a;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:698:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 50;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxflow_null_aware_cond__field()
      ..f = a
      ..v = b;
    final Fxflow_null_aware_cond__field? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    this.f = r;
  }
}

void flow_null_aware_cond__field() {
  p('fixture.dart:715:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_null_aware_cond__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__elem? next;
  int get v {
    p('fixture.dart:729:11 Fxflow_null_aware_cond__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:733:7 Fxflow_null_aware_cond__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:737:8 Fxflow_null_aware_cond__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:741:7 Fxflow_null_aware_cond__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:745:7 Fxflow_null_aware_cond__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:749:7 Fxflow_null_aware_cond__elem.call');
    return a;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:755:11 ctxElemI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__elem()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__elem? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return <int>[r];
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:771:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:784:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:788:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:792:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:796:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:800:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:804:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:810:5 ctxCallC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__call()
    ..f = a
    ..v = b;
  final Fxctrl_1__call? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:826:6 ctrl_1__call');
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
    p('fixture.dart:838:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:842:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:846:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:850:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:854:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:858:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:864:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:871:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__generic()
    ..f = a
    ..v = b;
  final Fxctrl_1__generic? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:893:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:897:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:901:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:905:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:909:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:913:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:919:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:926:6 ctrl_1__pkg');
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
    p('fixture.dart:938:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:942:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:946:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:950:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:954:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:958:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:964:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:967:17 func-lit');
    final c = 40;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxctrl_1__closure()
      ..f = a
      ..v = b;
    final Fxctrl_1__closure? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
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
    p('fixture.dart:991:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:995:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:999:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1003:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1007:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1011:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:1022:7 CtxImplC.run');
    final c = 40;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxctrl_1__iface()
      ..f = a
      ..v = b;
    final Fxctrl_1__iface? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:1039:6 ctrl_1__iface');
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
    p('fixture.dart:1052:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1056:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1060:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1064:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1068:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1072:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1081:8 CtxBoxC.run');
    final c = 40;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxctrl_1__field()
      ..f = a
      ..v = b;
    final Fxctrl_1__field? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:1098:6 ctrl_1__field');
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
    p('fixture.dart:1112:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1116:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1120:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1124:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1128:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1132:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:1138:11 ctxElemC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__elem()
    ..f = a
    ..v = b;
  final Fxctrl_1__elem? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:1154:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_section_field__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__mixin? next;
  int get v {
    p('fixture.dart:1167:11 Fxflow_section_field__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1171:7 Fxflow_section_field__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1175:8 Fxflow_section_field__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1179:7 Fxflow_section_field__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1183:7 Fxflow_section_field__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1187:7 Fxflow_section_field__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:1194:7 CtxMixinE.run');
    final c = 40;
    final u = 50;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    final o = Fxflow_section_field__mixin()
      ..f = a
      ..v = b;
    final Fxflow_section_field__mixin? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_section_field__mixin() {
  p('fixture.dart:1213:6 flow_section_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fxflow_null_aware_cond__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__mixin? next;
  int get v {
    p('fixture.dart:1226:11 Fxflow_null_aware_cond__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1230:7 Fxflow_null_aware_cond__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1234:8 Fxflow_null_aware_cond__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1238:7 Fxflow_null_aware_cond__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1242:7 Fxflow_null_aware_cond__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1246:7 Fxflow_null_aware_cond__mixin.call');
    return a;
  }
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:1253:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 50;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxflow_null_aware_cond__mixin()
      ..f = a
      ..v = b;
    final Fxflow_null_aware_cond__mixin? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_null_aware_cond__mixin() {
  p('fixture.dart:1272:6 flow_null_aware_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__mixin? next;
  int get v {
    p('fixture.dart:1285:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1289:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1293:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1297:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1301:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1305:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:1312:7 CtxMixinC.run');
    final c = 40;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxctrl_1__mixin()
      ..f = a
      ..v = b;
    final Fxctrl_1__mixin? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1331:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__call': flow_section_field__call, 'flow_section_field__generic': flow_section_field__generic, 'flow_section_field__file': flow_section_field__file, 'flow_section_field__pkg': flow_section_field__pkg, 'flow_section_field__closure': flow_section_field__closure, 'flow_section_field__iface': flow_section_field__iface, 'flow_section_field__field': flow_section_field__field, 'flow_section_field__elem': flow_section_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__file': flow_null_aware_cond__file, 'flow_null_aware_cond__pkg': flow_null_aware_cond__pkg, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_section_field__mixin': flow_section_field__mixin, 'flow_null_aware_cond__mixin': flow_null_aware_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
