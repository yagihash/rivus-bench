import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_call_through_ref__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_call_through_ref__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_call_through_ref__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_call_through_ref__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_call_through_ref__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_call_through_ref__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_call_through_ref__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:44:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__call();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

void flow_call_through_ref__call() {
  p('fixture.dart:54:6 flow_call_through_ref__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_call_through_ref__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__generic? next;
  int get v {
    p('fixture.dart:65:11 Fxflow_call_through_ref__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:69:7 Fxflow_call_through_ref__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:73:8 Fxflow_call_through_ref__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:77:7 Fxflow_call_through_ref__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:81:7 Fxflow_call_through_ref__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:85:7 Fxflow_call_through_ref__generic.call');
    return a;
  }
}

void flow_call_through_ref__generic() {
  p('fixture.dart:91:6 flow_call_through_ref__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:97:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__generic();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__file? next;
  int get v {
    p('fixture.dart:113:11 Fxflow_call_through_ref__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:117:7 Fxflow_call_through_ref__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:121:8 Fxflow_call_through_ref__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:125:7 Fxflow_call_through_ref__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:129:7 Fxflow_call_through_ref__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:133:7 Fxflow_call_through_ref__file.call');
    return a;
  }
}

void flow_call_through_ref__file() {
  p('fixture.dart:139:6 flow_call_through_ref__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_call_through_ref__pkg() {
  p('fixture.dart:145:6 flow_call_through_ref__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_call_through_ref__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__closure? next;
  int get v {
    p('fixture.dart:156:11 Fxflow_call_through_ref__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:160:7 Fxflow_call_through_ref__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:164:8 Fxflow_call_through_ref__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:168:7 Fxflow_call_through_ref__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:172:7 Fxflow_call_through_ref__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:176:7 Fxflow_call_through_ref__closure.call');
    return a;
  }
}

void flow_call_through_ref__closure() {
  p('fixture.dart:182:6 flow_call_through_ref__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:185:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__closure();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_call_through_ref__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__iface? next;
  int get v {
    p('fixture.dart:202:11 Fxflow_call_through_ref__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:206:7 Fxflow_call_through_ref__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:210:8 Fxflow_call_through_ref__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:214:7 Fxflow_call_through_ref__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:218:7 Fxflow_call_through_ref__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:222:7 Fxflow_call_through_ref__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:233:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__iface();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

void flow_call_through_ref__iface() {
  p('fixture.dart:244:6 flow_call_through_ref__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_call_through_ref__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__field? next;
  int get v {
    p('fixture.dart:256:11 Fxflow_call_through_ref__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:260:7 Fxflow_call_through_ref__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:264:8 Fxflow_call_through_ref__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:268:7 Fxflow_call_through_ref__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:272:7 Fxflow_call_through_ref__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:276:7 Fxflow_call_through_ref__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_call_through_ref__field() {
  p('fixture.dart:286:6 flow_call_through_ref__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__field();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__elem? next;
  int get v {
    p('fixture.dart:305:11 Fxflow_call_through_ref__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:309:7 Fxflow_call_through_ref__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:313:8 Fxflow_call_through_ref__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:317:7 Fxflow_call_through_ref__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:321:7 Fxflow_call_through_ref__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:325:7 Fxflow_call_through_ref__elem.call');
    return a;
  }
}

void flow_call_through_ref__elem() {
  p('fixture.dart:331:6 flow_call_through_ref__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__elem();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:349:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:353:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:357:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:361:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:365:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:369:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:375:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:385:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:396:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:400:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:404:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:408:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:412:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:416:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:422:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:428:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:444:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:448:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:452:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:456:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:460:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:464:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:470:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:476:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:487:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:491:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:495:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:499:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:503:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:507:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:513:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:516:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    final int Function(int) f = o;
    final r = f(a);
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
    p('fixture.dart:533:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:537:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:541:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:545:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:549:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:553:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:564:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:575:6 ctrl_1__iface');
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
    p('fixture.dart:587:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:591:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:595:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:599:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:603:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:607:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:617:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__field();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:636:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:640:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:644:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:648:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:652:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:656:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:662:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref__call': flow_call_through_ref__call, 'flow_call_through_ref__generic': flow_call_through_ref__generic, 'flow_call_through_ref__file': flow_call_through_ref__file, 'flow_call_through_ref__pkg': flow_call_through_ref__pkg, 'flow_call_through_ref__closure': flow_call_through_ref__closure, 'flow_call_through_ref__iface': flow_call_through_ref__iface, 'flow_call_through_ref__field': flow_call_through_ref__field, 'flow_call_through_ref__elem': flow_call_through_ref__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
