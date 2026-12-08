import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_call_through_ref__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__call? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_call_through_ref__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_call_through_ref__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_call_through_ref__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_call_through_ref__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_call_through_ref__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_call_through_ref__call.call');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:41:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__call();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

void flow_call_through_ref__call() {
  p('fixture.dart:51:6 flow_call_through_ref__call');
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
    p('fixture.dart:63:11 Fxflow_call_through_ref__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:67:7 Fxflow_call_through_ref__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:71:8 Fxflow_call_through_ref__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:75:7 Fxflow_call_through_ref__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:79:7 Fxflow_call_through_ref__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:83:7 Fxflow_call_through_ref__generic.call');
    return a;
  }
}

void flow_call_through_ref__generic() {
  p('fixture.dart:89:6 flow_call_through_ref__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:96:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__generic();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

class Fxflow_call_through_ref__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__closure? next;
  int get v {
    p('fixture.dart:112:11 Fxflow_call_through_ref__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:116:7 Fxflow_call_through_ref__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:120:8 Fxflow_call_through_ref__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:124:7 Fxflow_call_through_ref__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:128:7 Fxflow_call_through_ref__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:132:7 Fxflow_call_through_ref__closure.call');
    return a;
  }
}

void flow_call_through_ref__closure() {
  p('fixture.dart:138:6 flow_call_through_ref__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:141:17 func-lit');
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
    p('fixture.dart:159:11 Fxflow_call_through_ref__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:163:7 Fxflow_call_through_ref__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:167:8 Fxflow_call_through_ref__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:171:7 Fxflow_call_through_ref__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:175:7 Fxflow_call_through_ref__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:179:7 Fxflow_call_through_ref__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:190:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__iface();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

void flow_call_through_ref__iface() {
  p('fixture.dart:201:6 flow_call_through_ref__iface');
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
    p('fixture.dart:214:11 Fxflow_call_through_ref__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:218:7 Fxflow_call_through_ref__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:222:8 Fxflow_call_through_ref__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:226:7 Fxflow_call_through_ref__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:230:7 Fxflow_call_through_ref__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:234:7 Fxflow_call_through_ref__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:243:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__field();
    final int Function(int) f = o;
    final r = f(a);
    this.f = r;
  }
}

void flow_call_through_ref__field() {
  p('fixture.dart:254:6 flow_call_through_ref__field');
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
    p('fixture.dart:268:11 Fxflow_call_through_ref__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:272:7 Fxflow_call_through_ref__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:276:8 Fxflow_call_through_ref__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:280:7 Fxflow_call_through_ref__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:284:7 Fxflow_call_through_ref__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:288:7 Fxflow_call_through_ref__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:294:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__elem();
  final int Function(int) f = o;
  final r = f(a);
  return <int>[r];
}

void flow_call_through_ref__elem() {
  p('fixture.dart:304:6 flow_call_through_ref__elem');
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
    p('fixture.dart:317:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:321:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:325:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:329:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:333:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:337:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:343:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:353:6 ctrl_1__call');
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
    p('fixture.dart:365:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:369:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:373:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:377:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:381:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:385:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:391:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:398:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:414:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:418:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:422:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:426:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:430:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:434:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:440:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:443:17 func-lit');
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
    p('fixture.dart:461:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:465:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:469:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:473:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:477:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:481:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:492:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:503:6 ctrl_1__iface');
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
    p('fixture.dart:516:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:520:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:524:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:528:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:532:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:536:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:545:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__field();
    final int Function(int) f = o;
    final r = f(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:556:6 ctrl_1__field');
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
    p('fixture.dart:570:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:574:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:578:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:582:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:586:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:590:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:596:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final int Function(int) f = o;
  final r = f(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:606:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref__call': flow_call_through_ref__call, 'flow_call_through_ref__generic': flow_call_through_ref__generic, 'flow_call_through_ref__closure': flow_call_through_ref__closure, 'flow_call_through_ref__iface': flow_call_through_ref__iface, 'flow_call_through_ref__field': flow_call_through_ref__field, 'flow_call_through_ref__elem': flow_call_through_ref__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
