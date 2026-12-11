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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:44:6 ctxCallE');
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
  sink(r);
}

void flow_section_field__call() {
  p('fixture.dart:60:6 flow_section_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_section_field__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__generic? next;
  int get v {
    p('fixture.dart:71:11 Fxflow_section_field__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:75:7 Fxflow_section_field__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:79:8 Fxflow_section_field__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:83:7 Fxflow_section_field__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:87:7 Fxflow_section_field__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:91:7 Fxflow_section_field__generic.call');
    return a;
  }
}

void flow_section_field__generic() {
  p('fixture.dart:97:6 flow_section_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:103:6 ctxGenE');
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
  sink(r);
}

class Fxflow_section_field__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__file? next;
  int get v {
    p('fixture.dart:125:11 Fxflow_section_field__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:129:7 Fxflow_section_field__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:133:8 Fxflow_section_field__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:137:7 Fxflow_section_field__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:141:7 Fxflow_section_field__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:145:7 Fxflow_section_field__file.call');
    return a;
  }
}

void flow_section_field__file() {
  p('fixture.dart:151:6 flow_section_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_section_field__pkg() {
  p('fixture.dart:157:6 flow_section_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_section_field__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__closure? next;
  int get v {
    p('fixture.dart:168:11 Fxflow_section_field__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:172:7 Fxflow_section_field__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:176:8 Fxflow_section_field__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:180:7 Fxflow_section_field__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:184:7 Fxflow_section_field__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:188:7 Fxflow_section_field__closure.call');
    return a;
  }
}

void flow_section_field__closure() {
  p('fixture.dart:194:6 flow_section_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:197:17 func-lit');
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
    sink(r);
  };
  ctxCl();
}

class Fxflow_section_field__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__iface? next;
  int get v {
    p('fixture.dart:220:11 Fxflow_section_field__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:224:7 Fxflow_section_field__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:228:8 Fxflow_section_field__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:232:7 Fxflow_section_field__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:236:7 Fxflow_section_field__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:240:7 Fxflow_section_field__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:251:8 CtxImplE.run');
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
    sink(r);
  }
}

void flow_section_field__iface() {
  p('fixture.dart:268:6 flow_section_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_section_field__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__field? next;
  int get v {
    p('fixture.dart:280:11 Fxflow_section_field__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:284:7 Fxflow_section_field__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:288:8 Fxflow_section_field__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:292:7 Fxflow_section_field__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:296:7 Fxflow_section_field__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:300:7 Fxflow_section_field__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_section_field__field() {
  p('fixture.dart:310:6 flow_section_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(r);
}

class Fxflow_section_field__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__elem? next;
  int get v {
    p('fixture.dart:335:11 Fxflow_section_field__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:339:7 Fxflow_section_field__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:343:8 Fxflow_section_field__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:347:7 Fxflow_section_field__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:351:7 Fxflow_section_field__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:355:7 Fxflow_section_field__elem.call');
    return a;
  }
}

void flow_section_field__elem() {
  p('fixture.dart:361:6 flow_section_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(r);
}

class Fxflow_null_aware_cond__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__call? next;
  int get v {
    p('fixture.dart:385:11 Fxflow_null_aware_cond__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:389:7 Fxflow_null_aware_cond__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:393:8 Fxflow_null_aware_cond__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:397:7 Fxflow_null_aware_cond__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:401:7 Fxflow_null_aware_cond__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:405:7 Fxflow_null_aware_cond__call.call');
    return a;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:411:6 ctxCallI');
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
  sink(r);
}

void flow_null_aware_cond__call() {
  p('fixture.dart:427:6 flow_null_aware_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Fxflow_null_aware_cond__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__generic? next;
  int get v {
    p('fixture.dart:438:11 Fxflow_null_aware_cond__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:442:7 Fxflow_null_aware_cond__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:446:8 Fxflow_null_aware_cond__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:450:7 Fxflow_null_aware_cond__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:454:7 Fxflow_null_aware_cond__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:458:7 Fxflow_null_aware_cond__generic.call');
    return a;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:464:6 flow_null_aware_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:470:6 ctxGenI');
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
  sink(r);
}

class Fxflow_null_aware_cond__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__file? next;
  int get v {
    p('fixture.dart:492:11 Fxflow_null_aware_cond__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:496:7 Fxflow_null_aware_cond__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:500:8 Fxflow_null_aware_cond__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:504:7 Fxflow_null_aware_cond__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:508:7 Fxflow_null_aware_cond__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:512:7 Fxflow_null_aware_cond__file.call');
    return a;
  }
}

void flow_null_aware_cond__file() {
  p('fixture.dart:518:6 flow_null_aware_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_null_aware_cond__pkg() {
  p('fixture.dart:524:6 flow_null_aware_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

class Fxflow_null_aware_cond__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__closure? next;
  int get v {
    p('fixture.dart:535:11 Fxflow_null_aware_cond__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:539:7 Fxflow_null_aware_cond__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:543:8 Fxflow_null_aware_cond__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:547:7 Fxflow_null_aware_cond__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:551:7 Fxflow_null_aware_cond__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:555:7 Fxflow_null_aware_cond__closure.call');
    return a;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:561:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:564:17 func-lit');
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
    sink(r);
  };
  ctxCl();
}

class Fxflow_null_aware_cond__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__iface? next;
  int get v {
    p('fixture.dart:587:11 Fxflow_null_aware_cond__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:591:7 Fxflow_null_aware_cond__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:595:8 Fxflow_null_aware_cond__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:599:7 Fxflow_null_aware_cond__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:603:7 Fxflow_null_aware_cond__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:607:7 Fxflow_null_aware_cond__iface.call');
    return a;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:618:8 CtxImplI.run');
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
    sink(r);
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:635:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Fxflow_null_aware_cond__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__field? next;
  int get v {
    p('fixture.dart:647:11 Fxflow_null_aware_cond__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:651:7 Fxflow_null_aware_cond__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:655:8 Fxflow_null_aware_cond__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:659:7 Fxflow_null_aware_cond__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:663:7 Fxflow_null_aware_cond__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:667:7 Fxflow_null_aware_cond__field.call');
    return a;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_null_aware_cond__field() {
  p('fixture.dart:677:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(r);
}

class Fxflow_null_aware_cond__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__elem? next;
  int get v {
    p('fixture.dart:702:11 Fxflow_null_aware_cond__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:706:7 Fxflow_null_aware_cond__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:710:8 Fxflow_null_aware_cond__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:714:7 Fxflow_null_aware_cond__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:718:7 Fxflow_null_aware_cond__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:722:7 Fxflow_null_aware_cond__elem.call');
    return a;
  }
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:728:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:752:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:756:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:760:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:764:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:768:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:772:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:778:6 ctxCallC');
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
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:794:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:805:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:809:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:813:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:817:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:821:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:825:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:831:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:837:6 ctxGenC');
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
  sink(r);
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:859:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:863:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:867:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:871:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:875:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:879:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:885:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:891:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:902:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:906:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:910:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:914:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:918:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:922:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:928:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:931:17 func-lit');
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
    p('fixture.dart:954:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:958:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:962:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:966:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:970:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:974:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:985:8 CtxImplC.run');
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
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:1002:6 ctrl_1__iface');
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
    p('fixture.dart:1014:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1018:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1022:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1026:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1030:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1034:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:1044:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:1069:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1073:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1077:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1081:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1085:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1089:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:1095:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(r);
}

class Fxflow_section_field_string__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__call? next;
  String get v {
    p('fixture.dart:1119:14 Fxflow_section_field_string__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1123:7 Fxflow_section_field_string__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1127:8 Fxflow_section_field_string__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1131:10 Fxflow_section_field_string__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1135:10 Fxflow_section_field_string__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1139:10 Fxflow_section_field_string__call.call');
    return a;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:1145:6 ctxCallSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__call()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__call? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

void flow_section_field_string__call() {
  p('fixture.dart:1161:6 flow_section_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fxflow_section_field_string__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__generic? next;
  String get v {
    p('fixture.dart:1172:14 Fxflow_section_field_string__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1176:7 Fxflow_section_field_string__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1180:8 Fxflow_section_field_string__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1184:10 Fxflow_section_field_string__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1188:10 Fxflow_section_field_string__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1192:10 Fxflow_section_field_string__generic.call');
    return a;
  }
}

void flow_section_field_string__generic() {
  p('fixture.dart:1198:6 flow_section_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:1204:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__generic()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__generic? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxflow_section_field_string__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__file? next;
  String get v {
    p('fixture.dart:1226:14 Fxflow_section_field_string__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1230:7 Fxflow_section_field_string__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1234:8 Fxflow_section_field_string__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1238:10 Fxflow_section_field_string__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1242:10 Fxflow_section_field_string__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1246:10 Fxflow_section_field_string__file.call');
    return a;
  }
}

void flow_section_field_string__file() {
  p('fixture.dart:1252:6 flow_section_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_section_field_string__pkg() {
  p('fixture.dart:1258:6 flow_section_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fxflow_section_field_string__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__closure? next;
  String get v {
    p('fixture.dart:1269:14 Fxflow_section_field_string__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1273:7 Fxflow_section_field_string__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1277:8 Fxflow_section_field_string__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1281:10 Fxflow_section_field_string__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1285:10 Fxflow_section_field_string__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1289:10 Fxflow_section_field_string__closure.call');
    return a;
  }
}

void flow_section_field_string__closure() {
  p('fixture.dart:1295:6 flow_section_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1298:17 func-lit');
    final c = 40;
    final u = "c50";
    final a = ctxSrc;
    final b = "c20";
    final w = "c30";
    final o = Fxflow_section_field_string__closure()
      ..f = a
      ..v = b;
    final Fxflow_section_field_string__closure? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  };
  ctxCl();
}

class Fxflow_section_field_string__iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__iface? next;
  String get v {
    p('fixture.dart:1321:14 Fxflow_section_field_string__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1325:7 Fxflow_section_field_string__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1329:8 Fxflow_section_field_string__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1333:10 Fxflow_section_field_string__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1337:10 Fxflow_section_field_string__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1341:10 Fxflow_section_field_string__iface.call');
    return a;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:1352:8 CtxImplSE.run');
    final c = 40;
    final u = "c50";
    final a = ctxSrc;
    final b = "c20";
    final w = "c30";
    final o = Fxflow_section_field_string__iface()
      ..f = a
      ..v = b;
    final Fxflow_section_field_string__iface? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

void flow_section_field_string__iface() {
  p('fixture.dart:1369:6 flow_section_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fxflow_section_field_string__field {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__field? next;
  String get v {
    p('fixture.dart:1381:14 Fxflow_section_field_string__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1385:7 Fxflow_section_field_string__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1389:8 Fxflow_section_field_string__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1393:10 Fxflow_section_field_string__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1397:10 Fxflow_section_field_string__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1401:10 Fxflow_section_field_string__field.call');
    return a;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_section_field_string__field() {
  p('fixture.dart:1411:6 flow_section_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__field()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__field? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxflow_section_field_string__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__elem? next;
  String get v {
    p('fixture.dart:1436:14 Fxflow_section_field_string__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1440:7 Fxflow_section_field_string__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1444:8 Fxflow_section_field_string__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1448:10 Fxflow_section_field_string__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1452:10 Fxflow_section_field_string__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1456:10 Fxflow_section_field_string__elem.call');
    return a;
  }
}

void flow_section_field_string__elem() {
  p('fixture.dart:1462:6 flow_section_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__elem()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__elem? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxctrl_2__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call? next;
  String get v {
    p('fixture.dart:1486:14 Fxctrl_2__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1490:7 Fxctrl_2__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1494:8 Fxctrl_2__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1498:10 Fxctrl_2__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1502:10 Fxctrl_2__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1506:10 Fxctrl_2__call.call');
    return a;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:1512:6 ctxCallSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__call()
    ..f = a
    ..v = b;
  final Fxctrl_2__call? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:1528:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fxctrl_2__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic? next;
  String get v {
    p('fixture.dart:1539:14 Fxctrl_2__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1543:7 Fxctrl_2__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1547:8 Fxctrl_2__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1551:10 Fxctrl_2__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1555:10 Fxctrl_2__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1559:10 Fxctrl_2__generic.call');
    return a;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:1565:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:1571:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__generic()
    ..f = a
    ..v = b;
  final Fxctrl_2__generic? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxctrl_2__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__file? next;
  String get v {
    p('fixture.dart:1593:14 Fxctrl_2__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1597:7 Fxctrl_2__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1601:8 Fxctrl_2__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1605:10 Fxctrl_2__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1609:10 Fxctrl_2__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1613:10 Fxctrl_2__file.call');
    return a;
  }
}

void ctrl_2__file() {
  p('fixture.dart:1619:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:1625:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fxctrl_2__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure? next;
  String get v {
    p('fixture.dart:1636:14 Fxctrl_2__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1640:7 Fxctrl_2__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1644:8 Fxctrl_2__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1648:10 Fxctrl_2__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1652:10 Fxctrl_2__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1656:10 Fxctrl_2__closure.call');
    return a;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:1662:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1665:17 func-lit');
    final c = 40;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final w = "c30";
    final o = Fxctrl_2__closure()
      ..f = a
      ..v = b;
    final Fxctrl_2__closure? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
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
    p('fixture.dart:1688:14 Fxctrl_2__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1692:7 Fxctrl_2__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1696:8 Fxctrl_2__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1700:10 Fxctrl_2__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1704:10 Fxctrl_2__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1708:10 Fxctrl_2__iface.call');
    return a;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1719:8 CtxImplSC.run');
    final c = 40;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final w = "c30";
    final o = Fxctrl_2__iface()
      ..f = a
      ..v = b;
    final Fxctrl_2__iface? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1736:6 ctrl_2__iface');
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
    p('fixture.dart:1748:14 Fxctrl_2__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1752:7 Fxctrl_2__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1756:8 Fxctrl_2__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1760:10 Fxctrl_2__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1764:10 Fxctrl_2__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1768:10 Fxctrl_2__field.call');
    return a;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1778:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__field()
    ..f = a
    ..v = b;
  final Fxctrl_2__field? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxctrl_2__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__elem? next;
  String get v {
    p('fixture.dart:1803:14 Fxctrl_2__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1807:7 Fxctrl_2__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1811:8 Fxctrl_2__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1815:10 Fxctrl_2__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1819:10 Fxctrl_2__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1823:10 Fxctrl_2__elem.call');
    return a;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1829:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__elem()
    ..f = a
    ..v = b;
  final Fxctrl_2__elem? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxflow_section_field__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__mixin? next;
  int get v {
    p('fixture.dart:1853:11 Fxflow_section_field__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1857:7 Fxflow_section_field__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1861:8 Fxflow_section_field__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1865:7 Fxflow_section_field__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1869:7 Fxflow_section_field__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1873:7 Fxflow_section_field__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1880:8 CtxMixinE.run');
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
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_section_field__mixin() {
  p('fixture.dart:1899:6 flow_section_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Fxflow_null_aware_cond__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__mixin? next;
  int get v {
    p('fixture.dart:1911:11 Fxflow_null_aware_cond__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1915:7 Fxflow_null_aware_cond__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1919:8 Fxflow_null_aware_cond__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1923:7 Fxflow_null_aware_cond__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1927:7 Fxflow_null_aware_cond__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1931:7 Fxflow_null_aware_cond__mixin.call');
    return a;
  }
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:1938:8 CtxMixinI.run');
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
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_null_aware_cond__mixin() {
  p('fixture.dart:1957:6 flow_null_aware_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

class Fxctrl_1__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__mixin? next;
  int get v {
    p('fixture.dart:1969:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1973:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1977:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1981:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1985:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1989:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1996:8 CtxMixinC.run');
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
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:2015:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fxflow_section_field_string__mixin {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__mixin? next;
  String get v {
    p('fixture.dart:2027:14 Fxflow_section_field_string__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2031:7 Fxflow_section_field_string__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2035:8 Fxflow_section_field_string__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2039:10 Fxflow_section_field_string__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2043:10 Fxflow_section_field_string__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2047:10 Fxflow_section_field_string__mixin.call');
    return a;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:2054:8 CtxMixinSE.run');
    final c = 40;
    final u = "c50";
    final a = ctxSrc;
    final b = "c20";
    final w = "c30";
    final o = Fxflow_section_field_string__mixin()
      ..f = a
      ..v = b;
    final Fxflow_section_field_string__mixin? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_section_field_string__mixin() {
  p('fixture.dart:2073:6 flow_section_field_string__mixin');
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
    p('fixture.dart:2085:14 Fxctrl_2__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2089:7 Fxctrl_2__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2093:8 Fxctrl_2__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2097:10 Fxctrl_2__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2101:10 Fxctrl_2__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2105:10 Fxctrl_2__mixin.call');
    return a;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:2112:8 CtxMixinSC.run');
    final c = 40;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final w = "c30";
    final o = Fxctrl_2__mixin()
      ..f = a
      ..v = b;
    final Fxctrl_2__mixin? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:2131:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__call': flow_section_field__call, 'flow_section_field__generic': flow_section_field__generic, 'flow_section_field__file': flow_section_field__file, 'flow_section_field__pkg': flow_section_field__pkg, 'flow_section_field__closure': flow_section_field__closure, 'flow_section_field__iface': flow_section_field__iface, 'flow_section_field__field': flow_section_field__field, 'flow_section_field__elem': flow_section_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__file': flow_null_aware_cond__file, 'flow_null_aware_cond__pkg': flow_null_aware_cond__pkg, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_section_field_string__call': flow_section_field_string__call, 'flow_section_field_string__generic': flow_section_field_string__generic, 'flow_section_field_string__file': flow_section_field_string__file, 'flow_section_field_string__pkg': flow_section_field_string__pkg, 'flow_section_field_string__closure': flow_section_field_string__closure, 'flow_section_field_string__iface': flow_section_field_string__iface, 'flow_section_field_string__field': flow_section_field_string__field, 'flow_section_field_string__elem': flow_section_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_section_field__mixin': flow_section_field__mixin, 'flow_null_aware_cond__mixin': flow_null_aware_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_section_field_string__mixin': flow_section_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
