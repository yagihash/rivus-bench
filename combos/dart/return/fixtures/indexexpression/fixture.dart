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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:25:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__call();
  b[0] = a;
  final r = b[1];
  return r;
}

void flow_store_load__call() {
  p('fixture.dart:35:6 flow_store_load__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:44:16 Ixflow_store_load__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:48:17 Ixflow_store_load__generic.[]=');
    _v = x;
  }
}

void flow_store_load__generic() {
  p('fixture.dart:54:6 flow_store_load__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic();
  b[0] = a;
  final r = b[1];
  return r;
}

class Ixflow_store_load__file {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:74:16 Ixflow_store_load__file.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:78:17 Ixflow_store_load__file.[]=');
    _v = x;
  }
}

void flow_store_load__file() {
  p('fixture.dart:84:6 flow_store_load__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_store_load__pkg() {
  p('fixture.dart:91:6 flow_store_load__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:100:16 Ixflow_store_load__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:104:17 Ixflow_store_load__closure.[]=');
    _v = x;
  }
}

void flow_store_load__closure() {
  p('fixture.dart:110:6 flow_store_load__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:113:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixflow_store_load__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:128:16 Ixflow_store_load__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:132:17 Ixflow_store_load__iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:143:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

void flow_store_load__iface() {
  p('fixture.dart:154:6 flow_store_load__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixflow_store_load__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:164:16 Ixflow_store_load__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:168:17 Ixflow_store_load__field.[]=');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:177:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__field();
    b[0] = a;
    final r = b[1];
    this.f = r;
  }
}

void flow_store_load__field() {
  p('fixture.dart:188:6 flow_store_load__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ixflow_store_load__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:199:16 Ixflow_store_load__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:203:17 Ixflow_store_load__elem.[]=');
    _v = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:209:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__elem();
  b[0] = a;
  final r = b[1];
  return <int>[r];
}

void flow_store_load__elem() {
  p('fixture.dart:219:6 flow_store_load__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Ixctrl_1__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:229:16 Ixctrl_1__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:233:17 Ixctrl_1__call.[]=');
    _v = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:239:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__call();
  b[0] = a;
  final r = b[1];
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:249:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Ixctrl_1__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:258:16 Ixctrl_1__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:262:17 Ixctrl_1__generic.[]=');
    _v = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:268:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:275:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__generic();
  b[0] = a;
  final r = b[1];
  return r;
}

class Ixctrl_1__file {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:288:16 Ixctrl_1__file.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:292:17 Ixctrl_1__file.[]=');
    _v = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:298:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:305:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Ixctrl_1__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:314:16 Ixctrl_1__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:318:17 Ixctrl_1__closure.[]=');
    _v = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:324:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:327:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixctrl_1__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:342:16 Ixctrl_1__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:346:17 Ixctrl_1__iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:357:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:368:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixctrl_1__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:378:16 Ixctrl_1__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:382:17 Ixctrl_1__field.[]=');
    _v = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:391:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__field();
    b[0] = a;
    final r = b[1];
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:402:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ixctrl_1__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:413:16 Ixctrl_1__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:417:17 Ixctrl_1__elem.[]=');
    _v = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:423:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__elem();
  b[0] = a;
  final r = b[1];
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:433:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Ixflow_store_load__mixin {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:443:16 Ixflow_store_load__mixin.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:447:17 Ixflow_store_load__mixin.[]=');
    _v = x;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:454:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__mixin();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_store_load__mixin() {
  p('fixture.dart:467:6 flow_store_load__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Ixctrl_1__mixin {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:477:16 Ixctrl_1__mixin.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:481:17 Ixctrl_1__mixin.[]=');
    _v = x;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:488:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__mixin();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:501:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__call': flow_store_load__call, 'flow_store_load__generic': flow_store_load__generic, 'flow_store_load__file': flow_store_load__file, 'flow_store_load__pkg': flow_store_load__pkg, 'flow_store_load__closure': flow_store_load__closure, 'flow_store_load__iface': flow_store_load__iface, 'flow_store_load__field': flow_store_load__field, 'flow_store_load__elem': flow_store_load__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_store_load__mixin': flow_store_load__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
