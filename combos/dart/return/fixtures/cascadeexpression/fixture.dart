import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_section_field__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__call? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_section_field__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_section_field__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_section_field__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_section_field__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_section_field__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_section_field__call.call');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:41:5 ctxCallE');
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
  p('fixture.dart:57:6 flow_section_field__call');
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
    p('fixture.dart:69:11 Fxflow_section_field__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:73:7 Fxflow_section_field__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:77:8 Fxflow_section_field__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:81:7 Fxflow_section_field__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:85:7 Fxflow_section_field__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:89:7 Fxflow_section_field__generic.call');
    return a;
  }
}

void flow_section_field__generic() {
  p('fixture.dart:95:6 flow_section_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:102:5 ctxGenE');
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

class Fxflow_section_field__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__closure? next;
  int get v {
    p('fixture.dart:124:11 Fxflow_section_field__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:128:7 Fxflow_section_field__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:132:8 Fxflow_section_field__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:136:7 Fxflow_section_field__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:140:7 Fxflow_section_field__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:144:7 Fxflow_section_field__closure.call');
    return a;
  }
}

void flow_section_field__closure() {
  p('fixture.dart:150:6 flow_section_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:153:17 func-lit');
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
    p('fixture.dart:177:11 Fxflow_section_field__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:181:7 Fxflow_section_field__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:185:8 Fxflow_section_field__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:189:7 Fxflow_section_field__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:193:7 Fxflow_section_field__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:197:7 Fxflow_section_field__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:208:7 CtxImplE.run');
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
  p('fixture.dart:225:6 flow_section_field__iface');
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
    p('fixture.dart:238:11 Fxflow_section_field__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:242:7 Fxflow_section_field__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:246:8 Fxflow_section_field__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:250:7 Fxflow_section_field__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:254:7 Fxflow_section_field__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:258:7 Fxflow_section_field__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:267:8 CtxBoxE.run');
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
  p('fixture.dart:284:6 flow_section_field__field');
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
    p('fixture.dart:298:11 Fxflow_section_field__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:302:7 Fxflow_section_field__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:306:8 Fxflow_section_field__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:310:7 Fxflow_section_field__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:314:7 Fxflow_section_field__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:318:7 Fxflow_section_field__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:324:11 ctxElemE');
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
  p('fixture.dart:340:6 flow_section_field__elem');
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
    p('fixture.dart:353:11 Fxflow_null_aware_cond__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:357:7 Fxflow_null_aware_cond__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:361:8 Fxflow_null_aware_cond__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:365:7 Fxflow_null_aware_cond__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:369:7 Fxflow_null_aware_cond__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:373:7 Fxflow_null_aware_cond__call.call');
    return a;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:379:5 ctxCallI');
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
  p('fixture.dart:395:6 flow_null_aware_cond__call');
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
    p('fixture.dart:407:11 Fxflow_null_aware_cond__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:411:7 Fxflow_null_aware_cond__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:415:8 Fxflow_null_aware_cond__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:419:7 Fxflow_null_aware_cond__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:423:7 Fxflow_null_aware_cond__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:427:7 Fxflow_null_aware_cond__generic.call');
    return a;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:433:6 flow_null_aware_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:440:5 ctxGenI');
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

class Fxflow_null_aware_cond__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__closure? next;
  int get v {
    p('fixture.dart:462:11 Fxflow_null_aware_cond__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:466:7 Fxflow_null_aware_cond__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:470:8 Fxflow_null_aware_cond__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:474:7 Fxflow_null_aware_cond__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:478:7 Fxflow_null_aware_cond__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:482:7 Fxflow_null_aware_cond__closure.call');
    return a;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:488:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:491:17 func-lit');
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
    p('fixture.dart:515:11 Fxflow_null_aware_cond__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:519:7 Fxflow_null_aware_cond__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:523:8 Fxflow_null_aware_cond__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:527:7 Fxflow_null_aware_cond__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:531:7 Fxflow_null_aware_cond__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:535:7 Fxflow_null_aware_cond__iface.call');
    return a;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:546:7 CtxImplI.run');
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
  p('fixture.dart:563:6 flow_null_aware_cond__iface');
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
    p('fixture.dart:576:11 Fxflow_null_aware_cond__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:580:7 Fxflow_null_aware_cond__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:584:8 Fxflow_null_aware_cond__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:588:7 Fxflow_null_aware_cond__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:592:7 Fxflow_null_aware_cond__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:596:7 Fxflow_null_aware_cond__field.call');
    return a;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:605:8 CtxBoxI.run');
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
  p('fixture.dart:622:6 flow_null_aware_cond__field');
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
    p('fixture.dart:636:11 Fxflow_null_aware_cond__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:640:7 Fxflow_null_aware_cond__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:644:8 Fxflow_null_aware_cond__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:648:7 Fxflow_null_aware_cond__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:652:7 Fxflow_null_aware_cond__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:656:7 Fxflow_null_aware_cond__elem.call');
    return a;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:662:11 ctxElemI');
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
  p('fixture.dart:678:6 flow_null_aware_cond__elem');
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
    p('fixture.dart:691:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:695:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:699:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:703:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:707:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:711:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:717:5 ctxCallC');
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
  p('fixture.dart:733:6 ctrl_1__call');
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
    p('fixture.dart:745:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:749:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:753:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:757:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:761:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:765:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:771:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:778:5 ctxGenC');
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

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:800:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:804:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:808:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:812:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:816:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:820:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:826:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:829:17 func-lit');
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
    p('fixture.dart:853:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:857:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:861:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:865:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:869:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:873:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:884:7 CtxImplC.run');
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
  p('fixture.dart:901:6 ctrl_1__iface');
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
    p('fixture.dart:914:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:918:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:922:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:926:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:930:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:934:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:943:8 CtxBoxC.run');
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
  p('fixture.dart:960:6 ctrl_1__field');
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
    p('fixture.dart:974:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:978:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:982:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:986:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:990:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:994:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:1000:11 ctxElemC');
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
  p('fixture.dart:1016:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__call': flow_section_field__call, 'flow_section_field__generic': flow_section_field__generic, 'flow_section_field__closure': flow_section_field__closure, 'flow_section_field__iface': flow_section_field__iface, 'flow_section_field__field': flow_section_field__field, 'flow_section_field__elem': flow_section_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
