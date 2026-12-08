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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:41:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void flow_method_arg__call() {
  p('fixture.dart:52:6 flow_method_arg__call');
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
    p('fixture.dart:64:11 Fxflow_method_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:68:7 Fxflow_method_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:72:8 Fxflow_method_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:76:7 Fxflow_method_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:80:7 Fxflow_method_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:84:7 Fxflow_method_arg__generic.call');
    return a;
  }
}

void flow_method_arg__generic() {
  p('fixture.dart:90:6 flow_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:97:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

class Fxflow_method_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure? next;
  int get v {
    p('fixture.dart:114:11 Fxflow_method_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:118:7 Fxflow_method_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:122:8 Fxflow_method_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:126:7 Fxflow_method_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:130:7 Fxflow_method_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:134:7 Fxflow_method_arg__closure.call');
    return a;
  }
}

void flow_method_arg__closure() {
  p('fixture.dart:140:6 flow_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:143:17 func-lit');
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
    p('fixture.dart:162:11 Fxflow_method_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:166:7 Fxflow_method_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:170:8 Fxflow_method_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:174:7 Fxflow_method_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:178:7 Fxflow_method_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:182:7 Fxflow_method_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:193:7 CtxImplE.run');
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
  p('fixture.dart:205:6 flow_method_arg__iface');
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
    p('fixture.dart:218:11 Fxflow_method_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:222:7 Fxflow_method_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:226:8 Fxflow_method_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:230:7 Fxflow_method_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:234:7 Fxflow_method_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:238:7 Fxflow_method_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:247:8 CtxBoxE.run');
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
  p('fixture.dart:259:6 flow_method_arg__field');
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
    p('fixture.dart:273:11 Fxflow_method_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:277:7 Fxflow_method_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:281:8 Fxflow_method_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:285:7 Fxflow_method_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:289:7 Fxflow_method_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:293:7 Fxflow_method_arg__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:299:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__elem();
  o.f = b;
  final r = o.addf(a);
  return <int>[r];
}

void flow_method_arg__elem() {
  p('fixture.dart:310:6 flow_method_arg__elem');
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
    p('fixture.dart:323:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:327:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:331:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:335:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:339:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:343:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:349:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:360:6 ctrl_1__call');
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
    p('fixture.dart:372:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:376:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:380:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:384:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:388:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:392:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:398:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:405:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:422:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:426:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:430:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:434:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:438:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:442:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:448:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:451:17 func-lit');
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
    p('fixture.dart:470:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:474:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:478:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:482:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:486:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:490:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:501:7 CtxImplC.run');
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
  p('fixture.dart:513:6 ctrl_1__iface');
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
    p('fixture.dart:526:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:530:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:534:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:538:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:542:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:546:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:555:8 CtxBoxC.run');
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
  p('fixture.dart:567:6 ctrl_1__field');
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
    p('fixture.dart:581:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:585:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:589:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:593:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:597:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:601:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:607:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.f = b;
  final r = o.addf(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:618:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__call': flow_method_arg__call, 'flow_method_arg__generic': flow_method_arg__generic, 'flow_method_arg__closure': flow_method_arg__closure, 'flow_method_arg__iface': flow_method_arg__iface, 'flow_method_arg__field': flow_method_arg__field, 'flow_method_arg__elem': flow_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
