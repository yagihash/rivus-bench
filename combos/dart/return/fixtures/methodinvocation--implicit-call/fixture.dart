import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_implicit_call_arg_result__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__call? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_implicit_call_arg_result__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_implicit_call_arg_result__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_implicit_call_arg_result__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_implicit_call_arg_result__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_implicit_call_arg_result__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_implicit_call_arg_result__call.call');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:41:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__call();
  final r = o(a);
  return r;
}

void flow_implicit_call_arg_result__call() {
  p('fixture.dart:50:6 flow_implicit_call_arg_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__generic? next;
  int get v {
    p('fixture.dart:62:11 Fxflow_implicit_call_arg_result__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:66:7 Fxflow_implicit_call_arg_result__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:70:8 Fxflow_implicit_call_arg_result__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:74:7 Fxflow_implicit_call_arg_result__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:78:7 Fxflow_implicit_call_arg_result__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:82:7 Fxflow_implicit_call_arg_result__generic.call');
    return a;
  }
}

void flow_implicit_call_arg_result__generic() {
  p('fixture.dart:88:6 flow_implicit_call_arg_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:95:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__generic();
  final r = o(a);
  return r;
}

class Fxflow_implicit_call_arg_result__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__closure? next;
  int get v {
    p('fixture.dart:110:11 Fxflow_implicit_call_arg_result__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:114:7 Fxflow_implicit_call_arg_result__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:118:8 Fxflow_implicit_call_arg_result__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:122:7 Fxflow_implicit_call_arg_result__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:126:7 Fxflow_implicit_call_arg_result__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:130:7 Fxflow_implicit_call_arg_result__closure.call');
    return a;
  }
}

void flow_implicit_call_arg_result__closure() {
  p('fixture.dart:136:6 flow_implicit_call_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:139:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__closure();
    final r = o(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__iface? next;
  int get v {
    p('fixture.dart:156:11 Fxflow_implicit_call_arg_result__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:160:7 Fxflow_implicit_call_arg_result__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:164:8 Fxflow_implicit_call_arg_result__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:168:7 Fxflow_implicit_call_arg_result__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:172:7 Fxflow_implicit_call_arg_result__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:176:7 Fxflow_implicit_call_arg_result__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:187:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__iface();
    final r = o(a);
    return r;
  }
}

void flow_implicit_call_arg_result__iface() {
  p('fixture.dart:197:6 flow_implicit_call_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_implicit_call_arg_result__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__field? next;
  int get v {
    p('fixture.dart:210:11 Fxflow_implicit_call_arg_result__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:214:7 Fxflow_implicit_call_arg_result__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:218:8 Fxflow_implicit_call_arg_result__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:222:7 Fxflow_implicit_call_arg_result__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:226:7 Fxflow_implicit_call_arg_result__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:230:7 Fxflow_implicit_call_arg_result__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:239:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__field();
    final r = o(a);
    this.f = r;
  }
}

void flow_implicit_call_arg_result__field() {
  p('fixture.dart:249:6 flow_implicit_call_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__elem? next;
  int get v {
    p('fixture.dart:263:11 Fxflow_implicit_call_arg_result__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:267:7 Fxflow_implicit_call_arg_result__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:271:8 Fxflow_implicit_call_arg_result__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:275:7 Fxflow_implicit_call_arg_result__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:279:7 Fxflow_implicit_call_arg_result__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:283:7 Fxflow_implicit_call_arg_result__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:289:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__elem();
  final r = o(a);
  return <int>[r];
}

void flow_implicit_call_arg_result__elem() {
  p('fixture.dart:298:6 flow_implicit_call_arg_result__elem');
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
    p('fixture.dart:311:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:315:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:319:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:323:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:327:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:331:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:337:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final r = o(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:346:6 ctrl_1__call');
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
    p('fixture.dart:358:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:362:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:366:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:370:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:374:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:378:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:384:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:391:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final r = o(a);
  return r;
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
    final o = Fxctrl_1__closure();
    final r = o(a);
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
    p('fixture.dart:452:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:456:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:460:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:464:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:468:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:472:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:483:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final r = o(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:493:6 ctrl_1__iface');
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
    p('fixture.dart:506:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:510:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:514:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:518:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:522:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:526:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:535:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__field();
    final r = o(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:545:6 ctrl_1__field');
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
    p('fixture.dart:559:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:563:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:567:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:571:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:575:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:579:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:585:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final r = o(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:594:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__call': flow_implicit_call_arg_result__call, 'flow_implicit_call_arg_result__generic': flow_implicit_call_arg_result__generic, 'flow_implicit_call_arg_result__closure': flow_implicit_call_arg_result__closure, 'flow_implicit_call_arg_result__iface': flow_implicit_call_arg_result__iface, 'flow_implicit_call_arg_result__field': flow_implicit_call_arg_result__field, 'flow_implicit_call_arg_result__elem': flow_implicit_call_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
