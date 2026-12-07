import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:15:16 Ixflow_store_load__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:19:17 Ixflow_store_load__call.[]=');
    _v = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void flow_store_load__call() {
  p('fixture.dart:35:6 flow_store_load__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Ixflow_store_load__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:43:16 Ixflow_store_load__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:47:17 Ixflow_store_load__generic.[]=');
    _v = x;
  }
}

void flow_store_load__generic() {
  p('fixture.dart:53:6 flow_store_load__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load__file {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:72:16 Ixflow_store_load__file.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:76:17 Ixflow_store_load__file.[]=');
    _v = x;
  }
}

void flow_store_load__file() {
  p('fixture.dart:82:6 flow_store_load__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_store_load__pkg() {
  p('fixture.dart:88:6 flow_store_load__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Ixflow_store_load__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:96:16 Ixflow_store_load__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:100:17 Ixflow_store_load__closure.[]=');
    _v = x;
  }
}

void flow_store_load__closure() {
  p('fixture.dart:106:6 flow_store_load__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixflow_store_load__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:123:16 Ixflow_store_load__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:127:17 Ixflow_store_load__iface.[]=');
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
    final b = Ixflow_store_load__iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void flow_store_load__iface() {
  p('fixture.dart:149:6 flow_store_load__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Ixflow_store_load__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:158:16 Ixflow_store_load__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:162:17 Ixflow_store_load__field.[]=');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_store_load__field() {
  p('fixture.dart:172:6 flow_store_load__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__field();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:188:16 Ixflow_store_load__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:192:17 Ixflow_store_load__elem.[]=');
    _v = x;
  }
}

void flow_store_load__elem() {
  p('fixture.dart:198:6 flow_store_load__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__elem();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:213:16 Ixctrl_1__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:217:17 Ixctrl_1__call.[]=');
    _v = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:223:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:233:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Ixctrl_1__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:241:16 Ixctrl_1__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:245:17 Ixctrl_1__generic.[]=');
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
  final b = Ixctrl_1__generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__file {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:270:16 Ixctrl_1__file.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:274:17 Ixctrl_1__file.[]=');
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

class Ixctrl_1__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:294:16 Ixctrl_1__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:298:17 Ixctrl_1__closure.[]=');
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
    final b = Ixctrl_1__closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixctrl_1__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:321:16 Ixctrl_1__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:325:17 Ixctrl_1__iface.[]=');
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
    final b = Ixctrl_1__iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:347:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Ixctrl_1__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:356:16 Ixctrl_1__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:360:17 Ixctrl_1__field.[]=');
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
  final b = Ixctrl_1__field();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:386:16 Ixctrl_1__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:390:17 Ixctrl_1__elem.[]=');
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
  final b = Ixctrl_1__elem();
  b[0] = a;
  final r = b[1];
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__call': flow_store_load__call, 'flow_store_load__generic': flow_store_load__generic, 'flow_store_load__file': flow_store_load__file, 'flow_store_load__pkg': flow_store_load__pkg, 'flow_store_load__closure': flow_store_load__closure, 'flow_store_load__iface': flow_store_load__iface, 'flow_store_load__field': flow_store_load__field, 'flow_store_load__elem': flow_store_load__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
