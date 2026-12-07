import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_setter_arg__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__call? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_setter_arg__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_setter_arg__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_setter_arg__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_setter_arg__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_setter_arg__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_setter_arg__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:41:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

void flow_setter_arg__call() {
  p('fixture.dart:53:6 flow_setter_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_setter_arg__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__generic? next;
  int get v {
    p('fixture.dart:64:11 Fxflow_setter_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:68:7 Fxflow_setter_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:72:8 Fxflow_setter_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:76:7 Fxflow_setter_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:80:7 Fxflow_setter_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:84:7 Fxflow_setter_arg__generic.call');
    return a;
  }
}

void flow_setter_arg__generic() {
  p('fixture.dart:90:6 flow_setter_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:96:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_setter_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__closure? next;
  int get v {
    p('fixture.dart:114:11 Fxflow_setter_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:118:7 Fxflow_setter_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:122:8 Fxflow_setter_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:126:7 Fxflow_setter_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:130:7 Fxflow_setter_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:134:7 Fxflow_setter_arg__closure.call');
    return a;
  }
}

void flow_setter_arg__closure() {
  p('fixture.dart:140:6 flow_setter_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:143:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  };
  ctxCl();
}

class Fxflow_setter_arg__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__iface? next;
  int get v {
    p('fixture.dart:162:11 Fxflow_setter_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:166:7 Fxflow_setter_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:170:8 Fxflow_setter_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:174:7 Fxflow_setter_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:178:7 Fxflow_setter_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:182:7 Fxflow_setter_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:193:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

void flow_setter_arg__iface() {
  p('fixture.dart:206:6 flow_setter_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_setter_arg__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__field? next;
  int get v {
    p('fixture.dart:218:11 Fxflow_setter_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:222:7 Fxflow_setter_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:226:8 Fxflow_setter_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:230:7 Fxflow_setter_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:234:7 Fxflow_setter_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:238:7 Fxflow_setter_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_setter_arg__field() {
  p('fixture.dart:248:6 flow_setter_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__field();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_setter_arg__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__elem? next;
  int get v {
    p('fixture.dart:269:11 Fxflow_setter_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:273:7 Fxflow_setter_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:277:8 Fxflow_setter_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:281:7 Fxflow_setter_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:285:7 Fxflow_setter_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:289:7 Fxflow_setter_arg__elem.call');
    return a;
  }
}

void flow_setter_arg__elem() {
  p('fixture.dart:295:6 flow_setter_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:315:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:319:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:323:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:327:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:331:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:335:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:341:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:353:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:364:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:368:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:372:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:376:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:380:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:384:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:390:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:396:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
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
    final b = 20;
    final o = Fxctrl_1__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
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
    p('fixture.dart:462:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:466:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:470:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:474:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:478:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:482:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:493:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:506:6 ctrl_1__iface');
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
    p('fixture.dart:518:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:522:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:526:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:530:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:534:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:538:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:548:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__field();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:569:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:573:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:577:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:581:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:585:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:589:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:595:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__call': flow_setter_arg__call, 'flow_setter_arg__generic': flow_setter_arg__generic, 'flow_setter_arg__closure': flow_setter_arg__closure, 'flow_setter_arg__iface': flow_setter_arg__iface, 'flow_setter_arg__field': flow_setter_arg__field, 'flow_setter_arg__elem': flow_setter_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
