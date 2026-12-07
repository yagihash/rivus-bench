import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_implicit_call_arg_result__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_implicit_call_arg_result__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_implicit_call_arg_result__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_implicit_call_arg_result__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_implicit_call_arg_result__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_implicit_call_arg_result__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_implicit_call_arg_result__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:44:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__call();
  final r = o(a);
  sink(r);
}

void flow_implicit_call_arg_result__call() {
  p('fixture.dart:53:6 flow_implicit_call_arg_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_implicit_call_arg_result__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__generic? next;
  int get v {
    p('fixture.dart:64:11 Fxflow_implicit_call_arg_result__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:68:7 Fxflow_implicit_call_arg_result__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:72:8 Fxflow_implicit_call_arg_result__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:76:7 Fxflow_implicit_call_arg_result__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:80:7 Fxflow_implicit_call_arg_result__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:84:7 Fxflow_implicit_call_arg_result__generic.call');
    return a;
  }
}

void flow_implicit_call_arg_result__generic() {
  p('fixture.dart:90:6 flow_implicit_call_arg_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:96:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__generic();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__file? next;
  int get v {
    p('fixture.dart:111:11 Fxflow_implicit_call_arg_result__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:115:7 Fxflow_implicit_call_arg_result__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:119:8 Fxflow_implicit_call_arg_result__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:123:7 Fxflow_implicit_call_arg_result__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:127:7 Fxflow_implicit_call_arg_result__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:131:7 Fxflow_implicit_call_arg_result__file.call');
    return a;
  }
}

void flow_implicit_call_arg_result__file() {
  p('fixture.dart:137:6 flow_implicit_call_arg_result__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_implicit_call_arg_result__pkg() {
  p('fixture.dart:143:6 flow_implicit_call_arg_result__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_implicit_call_arg_result__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__closure? next;
  int get v {
    p('fixture.dart:154:11 Fxflow_implicit_call_arg_result__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:158:7 Fxflow_implicit_call_arg_result__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:162:8 Fxflow_implicit_call_arg_result__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:166:7 Fxflow_implicit_call_arg_result__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:170:7 Fxflow_implicit_call_arg_result__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:174:7 Fxflow_implicit_call_arg_result__closure.call');
    return a;
  }
}

void flow_implicit_call_arg_result__closure() {
  p('fixture.dart:180:6 flow_implicit_call_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:183:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__closure();
    final r = o(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_implicit_call_arg_result__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__iface? next;
  int get v {
    p('fixture.dart:199:11 Fxflow_implicit_call_arg_result__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:203:7 Fxflow_implicit_call_arg_result__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:207:8 Fxflow_implicit_call_arg_result__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:211:7 Fxflow_implicit_call_arg_result__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:215:7 Fxflow_implicit_call_arg_result__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:219:7 Fxflow_implicit_call_arg_result__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:230:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__iface();
    final r = o(a);
    sink(r);
  }
}

void flow_implicit_call_arg_result__iface() {
  p('fixture.dart:240:6 flow_implicit_call_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_implicit_call_arg_result__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__field? next;
  int get v {
    p('fixture.dart:252:11 Fxflow_implicit_call_arg_result__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:256:7 Fxflow_implicit_call_arg_result__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:260:8 Fxflow_implicit_call_arg_result__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:264:7 Fxflow_implicit_call_arg_result__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:268:7 Fxflow_implicit_call_arg_result__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:272:7 Fxflow_implicit_call_arg_result__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_implicit_call_arg_result__field() {
  p('fixture.dart:282:6 flow_implicit_call_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__field();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__elem? next;
  int get v {
    p('fixture.dart:300:11 Fxflow_implicit_call_arg_result__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:304:7 Fxflow_implicit_call_arg_result__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:308:8 Fxflow_implicit_call_arg_result__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:312:7 Fxflow_implicit_call_arg_result__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:316:7 Fxflow_implicit_call_arg_result__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:320:7 Fxflow_implicit_call_arg_result__elem.call');
    return a;
  }
}

void flow_implicit_call_arg_result__elem() {
  p('fixture.dart:326:6 flow_implicit_call_arg_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__elem();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:343:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:347:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:351:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:355:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:359:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:363:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:369:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final r = o(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:378:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:389:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:393:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:397:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:401:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:405:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:409:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:415:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:421:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:436:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:440:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:444:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:448:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:452:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:456:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:462:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:468:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:479:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:483:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:487:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:491:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:495:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:499:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:505:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:508:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    final r = o(a);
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
    p('fixture.dart:524:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:528:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:532:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:536:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:540:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:544:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:555:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final r = o(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:565:6 ctrl_1__iface');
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
    p('fixture.dart:577:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:581:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:585:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:589:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:593:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:597:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:607:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__field();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:625:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:629:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:633:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:637:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:641:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:645:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:651:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final r = o(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__call': flow_implicit_call_arg_result__call, 'flow_implicit_call_arg_result__generic': flow_implicit_call_arg_result__generic, 'flow_implicit_call_arg_result__file': flow_implicit_call_arg_result__file, 'flow_implicit_call_arg_result__pkg': flow_implicit_call_arg_result__pkg, 'flow_implicit_call_arg_result__closure': flow_implicit_call_arg_result__closure, 'flow_implicit_call_arg_result__iface': flow_implicit_call_arg_result__iface, 'flow_implicit_call_arg_result__field': flow_implicit_call_arg_result__field, 'flow_implicit_call_arg_result__elem': flow_implicit_call_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
