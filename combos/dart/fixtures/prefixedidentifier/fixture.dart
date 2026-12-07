import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:17:11 Fxflow_prefixed_field__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:21:7 Fxflow_prefixed_field__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:25:18 Fxflow_prefixed_field__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:29:14 Fxflow_prefixed_field__call.s');
    _s = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:35:6 ctxCallE');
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
  sink(x + y + z);
}

void flow_prefixed_field__call() {
  p('fixture.dart:51:6 flow_prefixed_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_prefixed_field__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:61:11 Fxflow_prefixed_field__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:65:7 Fxflow_prefixed_field__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:69:18 Fxflow_prefixed_field__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:73:14 Fxflow_prefixed_field__generic.s');
    _s = x;
  }
}

void flow_prefixed_field__generic() {
  p('fixture.dart:79:6 flow_prefixed_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:85:6 ctxGenE');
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
  sink(x + y + z);
}

class Fxflow_prefixed_field__file {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:106:11 Fxflow_prefixed_field__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:110:7 Fxflow_prefixed_field__file.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:114:18 Fxflow_prefixed_field__file.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:118:14 Fxflow_prefixed_field__file.s');
    _s = x;
  }
}

void flow_prefixed_field__file() {
  p('fixture.dart:124:6 flow_prefixed_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_prefixed_field__pkg() {
  p('fixture.dart:130:6 flow_prefixed_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_prefixed_field__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:140:11 Fxflow_prefixed_field__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:144:7 Fxflow_prefixed_field__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:148:18 Fxflow_prefixed_field__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:152:14 Fxflow_prefixed_field__closure.s');
    _s = x;
  }
}

void flow_prefixed_field__closure() {
  p('fixture.dart:158:6 flow_prefixed_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:161:17 func-lit');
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
    sink(x + y + z);
  };
  ctxCl();
}

class Fxflow_prefixed_field__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:183:11 Fxflow_prefixed_field__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:187:7 Fxflow_prefixed_field__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:191:18 Fxflow_prefixed_field__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:195:14 Fxflow_prefixed_field__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:206:8 CtxImplE.run');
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
    sink(x + y + z);
  }
}

void flow_prefixed_field__iface() {
  p('fixture.dart:223:6 flow_prefixed_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_prefixed_field__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:234:11 Fxflow_prefixed_field__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:238:7 Fxflow_prefixed_field__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:242:18 Fxflow_prefixed_field__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:246:14 Fxflow_prefixed_field__field.s');
    _s = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_prefixed_field__field() {
  p('fixture.dart:256:6 flow_prefixed_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x + y + z);
}

class Fxflow_prefixed_field__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:280:11 Fxflow_prefixed_field__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:284:7 Fxflow_prefixed_field__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:288:18 Fxflow_prefixed_field__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:292:14 Fxflow_prefixed_field__elem.s');
    _s = x;
  }
}

void flow_prefixed_field__elem() {
  p('fixture.dart:298:6 flow_prefixed_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x + y + z);
}

class Fxctrl_1__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:321:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:325:7 Fxctrl_1__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:329:18 Fxctrl_1__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:333:14 Fxctrl_1__call.s');
    _s = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:339:6 ctxCallC');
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
  sink(x + y + z);
}

void ctrl_1__call() {
  p('fixture.dart:355:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:365:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:369:7 Fxctrl_1__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:373:18 Fxctrl_1__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:377:14 Fxctrl_1__generic.s');
    _s = x;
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
  final c = 30;
  final o = Fxctrl_1__generic();
  o.f = a;
  o.v = b;
  Fxctrl_1__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__generic.s;
  sink(x + y + z);
}

class Fxctrl_1__file {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:410:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:414:7 Fxctrl_1__file.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:418:18 Fxctrl_1__file.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:422:14 Fxctrl_1__file.s');
    _s = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:428:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:434:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:444:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:448:7 Fxctrl_1__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:452:18 Fxctrl_1__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:456:14 Fxctrl_1__closure.s');
    _s = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:462:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:465:17 func-lit');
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
    sink(x + y + z);
  };
  ctxCl();
}

class Fxctrl_1__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:487:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:491:7 Fxctrl_1__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:495:18 Fxctrl_1__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:499:14 Fxctrl_1__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:510:8 CtxImplC.run');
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
    sink(x + y + z);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:527:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fxctrl_1__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:538:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:542:7 Fxctrl_1__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:546:18 Fxctrl_1__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:550:14 Fxctrl_1__field.s');
    _s = x;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:560:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x + y + z);
}

class Fxctrl_1__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:584:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:588:7 Fxctrl_1__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:592:18 Fxctrl_1__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:596:14 Fxctrl_1__elem.s');
    _s = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:602:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x + y + z);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__call': flow_prefixed_field__call, 'flow_prefixed_field__generic': flow_prefixed_field__generic, 'flow_prefixed_field__file': flow_prefixed_field__file, 'flow_prefixed_field__pkg': flow_prefixed_field__pkg, 'flow_prefixed_field__closure': flow_prefixed_field__closure, 'flow_prefixed_field__iface': flow_prefixed_field__iface, 'flow_prefixed_field__field': flow_prefixed_field__field, 'flow_prefixed_field__elem': flow_prefixed_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
