import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cpflow_operator_arg__call {
  int v = 0;
  Cpflow_operator_arg__call operator +(int by) {
    p('fixture.dart:15:38 Cpflow_operator_arg__call.+');
    return Cpflow_operator_arg__call()..v = v + by;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__call();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

void flow_operator_arg__call() {
  p('fixture.dart:32:6 flow_operator_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Cpflow_operator_arg__generic {
  int v = 0;
  Cpflow_operator_arg__generic operator +(int by) {
    p('fixture.dart:41:41 Cpflow_operator_arg__generic.+');
    return Cpflow_operator_arg__generic()..v = v + by;
  }
}

void flow_operator_arg__generic() {
  p('fixture.dart:47:6 flow_operator_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:54:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__generic();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

class Cpflow_operator_arg__file {
  int v = 0;
  Cpflow_operator_arg__file operator +(int by) {
    p('fixture.dart:68:38 Cpflow_operator_arg__file.+');
    return Cpflow_operator_arg__file()..v = v + by;
  }
}

void flow_operator_arg__file() {
  p('fixture.dart:74:6 flow_operator_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_operator_arg__pkg() {
  p('fixture.dart:81:6 flow_operator_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Cpflow_operator_arg__closure {
  int v = 0;
  Cpflow_operator_arg__closure operator +(int by) {
    p('fixture.dart:90:41 Cpflow_operator_arg__closure.+');
    return Cpflow_operator_arg__closure()..v = v + by;
  }
}

void flow_operator_arg__closure() {
  p('fixture.dart:96:6 flow_operator_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:99:17 func-lit');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__closure();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Cpflow_operator_arg__iface {
  int v = 0;
  Cpflow_operator_arg__iface operator +(int by) {
    p('fixture.dart:115:39 Cpflow_operator_arg__iface.+');
    return Cpflow_operator_arg__iface()..v = v + by;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:126:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__iface();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  }
}

void flow_operator_arg__iface() {
  p('fixture.dart:138:6 flow_operator_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Cpflow_operator_arg__field {
  int v = 0;
  Cpflow_operator_arg__field operator +(int by) {
    p('fixture.dart:148:39 Cpflow_operator_arg__field.+');
    return Cpflow_operator_arg__field()..v = v + by;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:157:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__field();
    b.v = 20;
    b += a;
    final r = b.v;
    this.f = r;
  }
}

void flow_operator_arg__field() {
  p('fixture.dart:169:6 flow_operator_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Cpflow_operator_arg__elem {
  int v = 0;
  Cpflow_operator_arg__elem operator +(int by) {
    p('fixture.dart:180:38 Cpflow_operator_arg__elem.+');
    return Cpflow_operator_arg__elem()..v = v + by;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:186:11 ctxElemE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__elem();
  b.v = 20;
  b += a;
  final r = b.v;
  return <int>[r];
}

void flow_operator_arg__elem() {
  p('fixture.dart:197:6 flow_operator_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Cpctrl_1__call {
  int v = 0;
  Cpctrl_1__call operator +(int by) {
    p('fixture.dart:207:27 Cpctrl_1__call.+');
    return Cpctrl_1__call()..v = v + by;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:213:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__call();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:224:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Cpctrl_1__generic {
  int v = 0;
  Cpctrl_1__generic operator +(int by) {
    p('fixture.dart:233:30 Cpctrl_1__generic.+');
    return Cpctrl_1__generic()..v = v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:239:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:246:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__generic();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

class Cpctrl_1__file {
  int v = 0;
  Cpctrl_1__file operator +(int by) {
    p('fixture.dart:260:27 Cpctrl_1__file.+');
    return Cpctrl_1__file()..v = v + by;
  }
}

void ctrl_1__file() {
  p('fixture.dart:266:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:273:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Cpctrl_1__closure {
  int v = 0;
  Cpctrl_1__closure operator +(int by) {
    p('fixture.dart:282:30 Cpctrl_1__closure.+');
    return Cpctrl_1__closure()..v = v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:288:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:291:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__closure();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Cpctrl_1__iface {
  int v = 0;
  Cpctrl_1__iface operator +(int by) {
    p('fixture.dart:307:28 Cpctrl_1__iface.+');
    return Cpctrl_1__iface()..v = v + by;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:318:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__iface();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:330:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Cpctrl_1__field {
  int v = 0;
  Cpctrl_1__field operator +(int by) {
    p('fixture.dart:340:28 Cpctrl_1__field.+');
    return Cpctrl_1__field()..v = v + by;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:349:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__field();
    b.v = 20;
    b += a;
    final r = b.v;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:361:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Cpctrl_1__elem {
  int v = 0;
  Cpctrl_1__elem operator +(int by) {
    p('fixture.dart:372:27 Cpctrl_1__elem.+');
    return Cpctrl_1__elem()..v = v + by;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:378:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__elem();
  b.v = 20;
  b += a;
  final r = b.v;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:389:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Cpflow_operator_arg__mixin {
  int v = 0;
  Cpflow_operator_arg__mixin operator +(int by) {
    p('fixture.dart:399:39 Cpflow_operator_arg__mixin.+');
    return Cpflow_operator_arg__mixin()..v = v + by;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:406:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__mixin();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_operator_arg__mixin() {
  p('fixture.dart:420:6 flow_operator_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Cpctrl_1__mixin {
  int v = 0;
  Cpctrl_1__mixin operator +(int by) {
    p('fixture.dart:430:28 Cpctrl_1__mixin.+');
    return Cpctrl_1__mixin()..v = v + by;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:437:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__mixin();
    b.v = 20;
    b += a;
    final r = b.v;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:451:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg__call': flow_operator_arg__call, 'flow_operator_arg__generic': flow_operator_arg__generic, 'flow_operator_arg__file': flow_operator_arg__file, 'flow_operator_arg__pkg': flow_operator_arg__pkg, 'flow_operator_arg__closure': flow_operator_arg__closure, 'flow_operator_arg__iface': flow_operator_arg__iface, 'flow_operator_arg__field': flow_operator_arg__field, 'flow_operator_arg__elem': flow_operator_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_operator_arg__mixin': flow_operator_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
