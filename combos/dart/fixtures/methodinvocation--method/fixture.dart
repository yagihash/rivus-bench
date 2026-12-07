import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_method_arg__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__call? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_method_arg__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_method_arg__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_method_arg__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_method_arg__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_method_arg__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_method_arg__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:41:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void flow_method_arg__call() {
  p('fixture.dart:52:6 flow_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_method_arg__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic? next;
  int get v {
    p('fixture.dart:63:11 Fxflow_method_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:67:7 Fxflow_method_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:71:8 Fxflow_method_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:75:7 Fxflow_method_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:79:7 Fxflow_method_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:83:7 Fxflow_method_arg__generic.call');
    return a;
  }
}

void flow_method_arg__generic() {
  p('fixture.dart:89:6 flow_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:95:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure? next;
  int get v {
    p('fixture.dart:112:11 Fxflow_method_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:116:7 Fxflow_method_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:120:8 Fxflow_method_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:124:7 Fxflow_method_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:128:7 Fxflow_method_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:132:7 Fxflow_method_arg__closure.call');
    return a;
  }
}

void flow_method_arg__closure() {
  p('fixture.dart:138:6 flow_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:141:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_method_arg__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface? next;
  int get v {
    p('fixture.dart:159:11 Fxflow_method_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:163:7 Fxflow_method_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:167:8 Fxflow_method_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:171:7 Fxflow_method_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:175:7 Fxflow_method_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:179:7 Fxflow_method_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:190:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void flow_method_arg__iface() {
  p('fixture.dart:202:6 flow_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_method_arg__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__field? next;
  int get v {
    p('fixture.dart:214:11 Fxflow_method_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:218:7 Fxflow_method_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:222:8 Fxflow_method_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:226:7 Fxflow_method_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:230:7 Fxflow_method_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:234:7 Fxflow_method_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_method_arg__field() {
  p('fixture.dart:244:6 flow_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__field();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_arg__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__elem? next;
  int get v {
    p('fixture.dart:264:11 Fxflow_method_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:268:7 Fxflow_method_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:272:8 Fxflow_method_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:276:7 Fxflow_method_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:280:7 Fxflow_method_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:284:7 Fxflow_method_arg__elem.call');
    return a;
  }
}

void flow_method_arg__elem() {
  p('fixture.dart:290:6 flow_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__elem();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:309:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:313:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:317:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:321:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:325:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:329:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:335:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:346:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:357:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:361:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:365:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:369:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:373:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:377:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:383:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:389:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:406:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:410:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:414:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:418:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:422:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:426:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:432:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:435:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure();
    o.f = b;
    final r = o.addf(a);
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
    p('fixture.dart:453:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:457:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:461:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:465:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:469:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:473:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:484:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:496:6 ctrl_1__iface');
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
    p('fixture.dart:508:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:512:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:516:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:520:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:524:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:528:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:538:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__field();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:558:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:562:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:566:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:570:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:574:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:578:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:584:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__call': flow_method_arg__call, 'flow_method_arg__generic': flow_method_arg__generic, 'flow_method_arg__closure': flow_method_arg__closure, 'flow_method_arg__iface': flow_method_arg__iface, 'flow_method_arg__field': flow_method_arg__field, 'flow_method_arg__elem': flow_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
