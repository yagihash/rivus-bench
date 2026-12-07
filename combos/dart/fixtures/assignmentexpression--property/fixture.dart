import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_field_store__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__call? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_field_store__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_field_store__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_field_store__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_field_store__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_field_store__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_field_store__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:41:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__call();
  o.f = a;
  final r = o.f;
  sink(r);
}

void flow_field_store__call() {
  p('fixture.dart:51:6 flow_field_store__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_field_store__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__generic? next;
  int get v {
    p('fixture.dart:62:11 Fxflow_field_store__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:66:7 Fxflow_field_store__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:70:8 Fxflow_field_store__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:74:7 Fxflow_field_store__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:78:7 Fxflow_field_store__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:82:7 Fxflow_field_store__generic.call');
    return a;
  }
}

void flow_field_store__generic() {
  p('fixture.dart:88:6 flow_field_store__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:94:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__generic();
  o.f = a;
  final r = o.f;
  sink(r);
}

class Fxflow_field_store__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__closure? next;
  int get v {
    p('fixture.dart:110:11 Fxflow_field_store__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:114:7 Fxflow_field_store__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:118:8 Fxflow_field_store__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:122:7 Fxflow_field_store__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:126:7 Fxflow_field_store__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:130:7 Fxflow_field_store__closure.call');
    return a;
  }
}

void flow_field_store__closure() {
  p('fixture.dart:136:6 flow_field_store__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:139:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_field_store__closure();
    o.f = a;
    final r = o.f;
    sink(r);
  };
  ctxCl();
}

class Fxflow_field_store__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__iface? next;
  int get v {
    p('fixture.dart:156:11 Fxflow_field_store__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:160:7 Fxflow_field_store__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:164:8 Fxflow_field_store__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:168:7 Fxflow_field_store__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:172:7 Fxflow_field_store__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:176:7 Fxflow_field_store__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:187:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_field_store__iface();
    o.f = a;
    final r = o.f;
    sink(r);
  }
}

void flow_field_store__iface() {
  p('fixture.dart:198:6 flow_field_store__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_field_store__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__field? next;
  int get v {
    p('fixture.dart:210:11 Fxflow_field_store__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:214:7 Fxflow_field_store__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:218:8 Fxflow_field_store__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:222:7 Fxflow_field_store__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:226:7 Fxflow_field_store__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:230:7 Fxflow_field_store__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_field_store__field() {
  p('fixture.dart:240:6 flow_field_store__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__field();
  o.f = a;
  final r = o.f;
  sink(r);
}

class Fxflow_field_store__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__elem? next;
  int get v {
    p('fixture.dart:259:11 Fxflow_field_store__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:263:7 Fxflow_field_store__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:267:8 Fxflow_field_store__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:271:7 Fxflow_field_store__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:275:7 Fxflow_field_store__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:279:7 Fxflow_field_store__elem.call');
    return a;
  }
}

void flow_field_store__elem() {
  p('fixture.dart:285:6 flow_field_store__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__elem();
  o.f = a;
  final r = o.f;
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:303:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:307:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:311:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:315:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:319:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:323:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:329:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  o.f = a;
  final r = o.f;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:339:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:350:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:354:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:358:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:362:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:366:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:370:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:376:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:382:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  o.f = a;
  final r = o.f;
  sink(r);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:398:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:402:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:406:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:410:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:414:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:418:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:424:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:427:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    o.f = a;
    final r = o.f;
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
    p('fixture.dart:444:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:448:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:452:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:456:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:460:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:464:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:475:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    o.f = a;
    final r = o.f;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:486:6 ctrl_1__iface');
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
    p('fixture.dart:498:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:502:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:506:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:510:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:514:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:518:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:528:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__field();
  o.f = a;
  final r = o.f;
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:547:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:551:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:555:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:559:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:563:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:567:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:573:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  o.f = a;
  final r = o.f;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_field_store__call': flow_field_store__call, 'flow_field_store__generic': flow_field_store__generic, 'flow_field_store__closure': flow_field_store__closure, 'flow_field_store__iface': flow_field_store__iface, 'flow_field_store__field': flow_field_store__field, 'flow_field_store__elem': flow_field_store__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
