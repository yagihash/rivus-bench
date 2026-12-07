import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_set_get__call {
  int _v = 0;
  int get v {
    p('fixture.dart:15:11 Bxflow_set_get__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Bxflow_set_get__call.v');
    _v = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__call();
  b.v = a;
  final r = b.v;
  sink(r);
}

void flow_set_get__call() {
  p('fixture.dart:35:6 flow_set_get__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_set_get__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:43:11 Bxflow_set_get__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:47:7 Bxflow_set_get__generic.v');
    _v = x;
  }
}

void flow_set_get__generic() {
  p('fixture.dart:53:6 flow_set_get__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__generic();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get__file {
  int _v = 0;
  int get v {
    p('fixture.dart:72:11 Bxflow_set_get__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:76:7 Bxflow_set_get__file.v');
    _v = x;
  }
}

void flow_set_get__file() {
  p('fixture.dart:82:6 flow_set_get__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_set_get__pkg() {
  p('fixture.dart:88:6 flow_set_get__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bxflow_set_get__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:96:11 Bxflow_set_get__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:100:7 Bxflow_set_get__closure.v');
    _v = x;
  }
}

void flow_set_get__closure() {
  p('fixture.dart:106:6 flow_set_get__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__closure();
    b.v = a;
    final r = b.v;
    sink(r);
  };
  ctxCl();
}

class Bxflow_set_get__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:123:11 Bxflow_set_get__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:127:7 Bxflow_set_get__iface.v');
    _v = x;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:138:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__iface();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

void flow_set_get__iface() {
  p('fixture.dart:149:6 flow_set_get__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_set_get__field {
  int _v = 0;
  int get v {
    p('fixture.dart:158:11 Bxflow_set_get__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:162:7 Bxflow_set_get__field.v');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_set_get__field() {
  p('fixture.dart:172:6 flow_set_get__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__field();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:188:11 Bxflow_set_get__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:192:7 Bxflow_set_get__elem.v');
    _v = x;
  }
}

void flow_set_get__elem() {
  p('fixture.dart:198:6 flow_set_get__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__elem();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__call {
  int _v = 0;
  int get v {
    p('fixture.dart:213:11 Bxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:217:7 Bxctrl_1__call.v');
    _v = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:223:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  b.v = a;
  final r = b.v;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:233:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:241:11 Bxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:245:7 Bxctrl_1__generic.v');
    _v = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:251:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:257:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__generic();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__file {
  int _v = 0;
  int get v {
    p('fixture.dart:270:11 Bxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:274:7 Bxctrl_1__file.v');
    _v = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:280:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:286:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Bxctrl_1__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:294:11 Bxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:298:7 Bxctrl_1__closure.v');
    _v = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:304:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:307:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__closure();
    b.v = a;
    final r = b.v;
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:321:11 Bxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:325:7 Bxctrl_1__iface.v');
    _v = x;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__iface();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:347:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  int _v = 0;
  int get v {
    p('fixture.dart:356:11 Bxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:360:7 Bxctrl_1__field.v');
    _v = x;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:370:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__field();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:386:11 Bxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:390:7 Bxctrl_1__elem.v');
    _v = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:396:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  b.v = a;
  final r = b.v;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__call': flow_set_get__call, 'flow_set_get__generic': flow_set_get__generic, 'flow_set_get__file': flow_set_get__file, 'flow_set_get__pkg': flow_set_get__pkg, 'flow_set_get__closure': flow_set_get__closure, 'flow_set_get__iface': flow_set_get__iface, 'flow_set_get__field': flow_set_get__field, 'flow_set_get__elem': flow_set_get__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
