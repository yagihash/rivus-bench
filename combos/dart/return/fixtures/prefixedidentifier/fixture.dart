import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:14:11 Fxflow_prefixed_field__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:18:7 Fxflow_prefixed_field__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:22:18 Fxflow_prefixed_field__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:26:14 Fxflow_prefixed_field__call.s');
    _s = x;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:32:5 ctxCallE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__call();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__call.s;
  return x + y + z;
}

void flow_prefixed_field__call() {
  p('fixture.dart:48:6 flow_prefixed_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_prefixed_field__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:59:11 Fxflow_prefixed_field__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:63:7 Fxflow_prefixed_field__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:67:18 Fxflow_prefixed_field__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:71:14 Fxflow_prefixed_field__generic.s');
    _s = x;
  }
}

void flow_prefixed_field__generic() {
  p('fixture.dart:77:6 flow_prefixed_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:84:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__generic();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__generic.s;
  return x + y + z;
}

class Fxflow_prefixed_field__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:105:11 Fxflow_prefixed_field__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:109:7 Fxflow_prefixed_field__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:113:18 Fxflow_prefixed_field__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:117:14 Fxflow_prefixed_field__closure.s');
    _s = x;
  }
}

void flow_prefixed_field__closure() {
  p('fixture.dart:123:6 flow_prefixed_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:126:17 func-lit');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__closure();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__closure.s;
    return x + y + z;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_prefixed_field__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:149:11 Fxflow_prefixed_field__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:153:7 Fxflow_prefixed_field__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:157:18 Fxflow_prefixed_field__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:161:14 Fxflow_prefixed_field__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:172:7 CtxImplE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__iface();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__iface.s;
    return x + y + z;
  }
}

void flow_prefixed_field__iface() {
  p('fixture.dart:189:6 flow_prefixed_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_prefixed_field__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:201:11 Fxflow_prefixed_field__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:205:7 Fxflow_prefixed_field__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:209:18 Fxflow_prefixed_field__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:213:14 Fxflow_prefixed_field__field.s');
    _s = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:222:8 CtxBoxE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__field();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__field.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__field.s;
    this.f = x + y + z;
  }
}

void flow_prefixed_field__field() {
  p('fixture.dart:239:6 flow_prefixed_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_prefixed_field__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:252:11 Fxflow_prefixed_field__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:256:7 Fxflow_prefixed_field__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:260:18 Fxflow_prefixed_field__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:264:14 Fxflow_prefixed_field__elem.s');
    _s = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:270:11 ctxElemE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__elem();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__elem.s;
  return <int>[x + y + z];
}

void flow_prefixed_field__elem() {
  p('fixture.dart:286:6 flow_prefixed_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxctrl_1__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:298:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:302:7 Fxctrl_1__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:306:18 Fxctrl_1__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:310:14 Fxctrl_1__call.s');
    _s = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:316:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__call();
  o.f = a;
  o.v = b;
  Fxctrl_1__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__call.s;
  return x + y + z;
}

void ctrl_1__call() {
  p('fixture.dart:332:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:343:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:347:7 Fxctrl_1__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:351:18 Fxctrl_1__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:355:14 Fxctrl_1__generic.s');
    _s = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:361:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:368:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__generic();
  o.f = a;
  o.v = b;
  Fxctrl_1__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__generic.s;
  return x + y + z;
}

class Fxctrl_1__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:389:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:393:7 Fxctrl_1__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:397:18 Fxctrl_1__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:401:14 Fxctrl_1__closure.s');
    _s = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:407:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:410:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__closure();
    o.f = a;
    o.v = b;
    Fxctrl_1__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__closure.s;
    return x + y + z;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:433:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:437:7 Fxctrl_1__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:441:18 Fxctrl_1__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:445:14 Fxctrl_1__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:456:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__iface();
    o.f = a;
    o.v = b;
    Fxctrl_1__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__iface.s;
    return x + y + z;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:473:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:485:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:489:7 Fxctrl_1__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:493:18 Fxctrl_1__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:497:14 Fxctrl_1__field.s');
    _s = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:506:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__field();
    o.f = a;
    o.v = b;
    Fxctrl_1__field.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__field.s;
    this.f = x + y + z;
  }
}

void ctrl_1__field() {
  p('fixture.dart:523:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:536:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:540:7 Fxctrl_1__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:544:18 Fxctrl_1__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:548:14 Fxctrl_1__elem.s');
    _s = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:554:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__elem();
  o.f = a;
  o.v = b;
  Fxctrl_1__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__elem.s;
  return <int>[x + y + z];
}

void ctrl_1__elem() {
  p('fixture.dart:570:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__call': flow_prefixed_field__call, 'flow_prefixed_field__generic': flow_prefixed_field__generic, 'flow_prefixed_field__closure': flow_prefixed_field__closure, 'flow_prefixed_field__iface': flow_prefixed_field__iface, 'flow_prefixed_field__field': flow_prefixed_field__field, 'flow_prefixed_field__elem': flow_prefixed_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
