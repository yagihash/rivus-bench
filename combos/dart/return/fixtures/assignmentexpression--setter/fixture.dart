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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:41:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

void flow_setter_arg__call() {
  p('fixture.dart:53:6 flow_setter_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_setter_arg__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__generic? next;
  int get v {
    p('fixture.dart:65:11 Fxflow_setter_arg__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:69:7 Fxflow_setter_arg__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:73:8 Fxflow_setter_arg__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:77:7 Fxflow_setter_arg__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:81:7 Fxflow_setter_arg__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:85:7 Fxflow_setter_arg__generic.call');
    return a;
  }
}

void flow_setter_arg__generic() {
  p('fixture.dart:91:6 flow_setter_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:98:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

class Fxflow_setter_arg__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__closure? next;
  int get v {
    p('fixture.dart:116:11 Fxflow_setter_arg__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:120:7 Fxflow_setter_arg__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:124:8 Fxflow_setter_arg__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:128:7 Fxflow_setter_arg__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:132:7 Fxflow_setter_arg__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:136:7 Fxflow_setter_arg__closure.call');
    return a;
  }
}

void flow_setter_arg__closure() {
  p('fixture.dart:142:6 flow_setter_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:145:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_setter_arg__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__iface? next;
  int get v {
    p('fixture.dart:165:11 Fxflow_setter_arg__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:169:7 Fxflow_setter_arg__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:173:8 Fxflow_setter_arg__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:177:7 Fxflow_setter_arg__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:181:7 Fxflow_setter_arg__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:185:7 Fxflow_setter_arg__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:196:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

void flow_setter_arg__iface() {
  p('fixture.dart:209:6 flow_setter_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_setter_arg__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__field? next;
  int get v {
    p('fixture.dart:222:11 Fxflow_setter_arg__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:226:7 Fxflow_setter_arg__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:230:8 Fxflow_setter_arg__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:234:7 Fxflow_setter_arg__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:238:7 Fxflow_setter_arg__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:242:7 Fxflow_setter_arg__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:251:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__field();
    o.v = a;
    o.v += b;
    final r = o.v;
    this.f = r;
  }
}

void flow_setter_arg__field() {
  p('fixture.dart:264:6 flow_setter_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_setter_arg__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__elem? next;
  int get v {
    p('fixture.dart:278:11 Fxflow_setter_arg__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:282:7 Fxflow_setter_arg__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:286:8 Fxflow_setter_arg__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:290:7 Fxflow_setter_arg__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:294:7 Fxflow_setter_arg__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:298:7 Fxflow_setter_arg__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:304:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  return <int>[r];
}

void flow_setter_arg__elem() {
  p('fixture.dart:316:6 flow_setter_arg__elem');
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
    p('fixture.dart:329:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:333:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:337:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:341:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:345:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:349:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:355:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:367:6 ctrl_1__call');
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
    p('fixture.dart:379:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:383:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:387:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:391:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:395:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:399:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:405:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:412:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:430:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:434:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:438:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:442:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:446:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:450:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:456:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:459:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure();
    o.v = a;
    o.v += b;
    final r = o.v;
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
    p('fixture.dart:479:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:483:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:487:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:491:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:495:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:499:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:510:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:523:6 ctrl_1__iface');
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
    p('fixture.dart:536:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:540:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:544:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:548:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:552:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:556:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:565:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__field();
    o.v = a;
    o.v += b;
    final r = o.v;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:578:6 ctrl_1__field');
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
    p('fixture.dart:592:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:596:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:600:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:604:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:608:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:612:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:618:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__elem();
  o.v = a;
  o.v += b;
  final r = o.v;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:630:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__call': flow_setter_arg__call, 'flow_setter_arg__generic': flow_setter_arg__generic, 'flow_setter_arg__closure': flow_setter_arg__closure, 'flow_setter_arg__iface': flow_setter_arg__iface, 'flow_setter_arg__field': flow_setter_arg__field, 'flow_setter_arg__elem': flow_setter_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
