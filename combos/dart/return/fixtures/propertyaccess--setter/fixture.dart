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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:25:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__call();
  b.v = a;
  final r = b.v;
  return r;
}

void flow_set_get__call() {
  p('fixture.dart:35:6 flow_set_get__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bxflow_set_get__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:44:11 Bxflow_set_get__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:48:7 Bxflow_set_get__generic.v');
    _v = x;
  }
}

void flow_set_get__generic() {
  p('fixture.dart:54:6 flow_set_get__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__generic();
  b.v = a;
  final r = b.v;
  return r;
}

class Bxflow_set_get__file {
  int _v = 0;
  int get v {
    p('fixture.dart:74:11 Bxflow_set_get__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:78:7 Bxflow_set_get__file.v');
    _v = x;
  }
}

void flow_set_get__file() {
  p('fixture.dart:84:6 flow_set_get__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_set_get__pkg() {
  p('fixture.dart:91:6 flow_set_get__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Bxflow_set_get__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:100:11 Bxflow_set_get__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:104:7 Bxflow_set_get__closure.v');
    _v = x;
  }
}

void flow_set_get__closure() {
  p('fixture.dart:110:6 flow_set_get__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:113:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__closure();
    b.v = a;
    final r = b.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxflow_set_get__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:128:11 Bxflow_set_get__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:132:7 Bxflow_set_get__iface.v');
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
    final b = Bxflow_set_get__iface();
    b.v = a;
    final r = b.v;
    return r;
  }
}

void flow_set_get__iface() {
  p('fixture.dart:154:6 flow_set_get__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxflow_set_get__field {
  int _v = 0;
  int get v {
    p('fixture.dart:164:11 Bxflow_set_get__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:168:7 Bxflow_set_get__field.v');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:177:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__field();
    b.v = a;
    final r = b.v;
    this.f = r;
  }
}

void flow_set_get__field() {
  p('fixture.dart:188:6 flow_set_get__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxflow_set_get__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:199:11 Bxflow_set_get__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:203:7 Bxflow_set_get__elem.v');
    _v = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:209:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__elem();
  b.v = a;
  final r = b.v;
  return <int>[r];
}

void flow_set_get__elem() {
  p('fixture.dart:219:6 flow_set_get__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxctrl_1__call {
  int _v = 0;
  int get v {
    p('fixture.dart:229:11 Bxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:233:7 Bxctrl_1__call.v');
    _v = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:239:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  b.v = a;
  final r = b.v;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:249:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:258:11 Bxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:262:7 Bxctrl_1__generic.v');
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
  final b = Bxctrl_1__generic();
  b.v = a;
  final r = b.v;
  return r;
}

class Bxctrl_1__file {
  int _v = 0;
  int get v {
    p('fixture.dart:288:11 Bxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:292:7 Bxctrl_1__file.v');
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

class Bxctrl_1__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:314:11 Bxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:318:7 Bxctrl_1__closure.v');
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
    final b = Bxctrl_1__closure();
    b.v = a;
    final r = b.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxctrl_1__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:342:11 Bxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:346:7 Bxctrl_1__iface.v');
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
    final b = Bxctrl_1__iface();
    b.v = a;
    final r = b.v;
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

class Bxctrl_1__field {
  int _v = 0;
  int get v {
    p('fixture.dart:378:11 Bxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:382:7 Bxctrl_1__field.v');
    _v = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:391:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__field();
    b.v = a;
    final r = b.v;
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

class Bxctrl_1__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:413:11 Bxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:417:7 Bxctrl_1__elem.v');
    _v = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:423:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  b.v = a;
  final r = b.v;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:433:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxflow_set_get__mixin {
  int _v = 0;
  int get v {
    p('fixture.dart:443:11 Bxflow_set_get__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:447:7 Bxflow_set_get__mixin.v');
    _v = x;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:454:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__mixin();
    b.v = a;
    final r = b.v;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_set_get__mixin() {
  p('fixture.dart:467:6 flow_set_get__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Bxctrl_1__mixin {
  int _v = 0;
  int get v {
    p('fixture.dart:477:11 Bxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:481:7 Bxctrl_1__mixin.v');
    _v = x;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:488:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__mixin();
    b.v = a;
    final r = b.v;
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

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__call': flow_set_get__call, 'flow_set_get__generic': flow_set_get__generic, 'flow_set_get__file': flow_set_get__file, 'flow_set_get__pkg': flow_set_get__pkg, 'flow_set_get__closure': flow_set_get__closure, 'flow_set_get__iface': flow_set_get__iface, 'flow_set_get__field': flow_set_get__field, 'flow_set_get__elem': flow_set_get__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_set_get__mixin': flow_set_get__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
