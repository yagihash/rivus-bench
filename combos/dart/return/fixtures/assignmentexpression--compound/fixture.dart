import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cpflow_operator_arg__call {
  int v = 0;
  Cpflow_operator_arg__call operator +(int by) {
    p('fixture.dart:12:38 Cpflow_operator_arg__call.+');
    return Cpflow_operator_arg__call()..v = v + by;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__call();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

void flow_operator_arg__call() {
  p('fixture.dart:29:6 flow_operator_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Cpflow_operator_arg__generic {
  int v = 0;
  Cpflow_operator_arg__generic operator +(int by) {
    p('fixture.dart:38:41 Cpflow_operator_arg__generic.+');
    return Cpflow_operator_arg__generic()..v = v + by;
  }
}

void flow_operator_arg__generic() {
  p('fixture.dart:44:6 flow_operator_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__generic();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

class Cpflow_operator_arg__closure {
  int v = 0;
  Cpflow_operator_arg__closure operator +(int by) {
    p('fixture.dart:65:41 Cpflow_operator_arg__closure.+');
    return Cpflow_operator_arg__closure()..v = v + by;
  }
}

void flow_operator_arg__closure() {
  p('fixture.dart:71:6 flow_operator_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:74:17 func-lit');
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
    p('fixture.dart:90:39 Cpflow_operator_arg__iface.+');
    return Cpflow_operator_arg__iface()..v = v + by;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:101:7 CtxImplE.run');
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
  p('fixture.dart:113:6 flow_operator_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Cpflow_operator_arg__field {
  int v = 0;
  Cpflow_operator_arg__field operator +(int by) {
    p('fixture.dart:123:39 Cpflow_operator_arg__field.+');
    return Cpflow_operator_arg__field()..v = v + by;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:132:8 CtxBoxE.run');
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
  p('fixture.dart:144:6 flow_operator_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Cpflow_operator_arg__elem {
  int v = 0;
  Cpflow_operator_arg__elem operator +(int by) {
    p('fixture.dart:155:38 Cpflow_operator_arg__elem.+');
    return Cpflow_operator_arg__elem()..v = v + by;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:161:11 ctxElemE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__elem();
  b.v = 20;
  b += a;
  final r = b.v;
  return <int>[r];
}

void flow_operator_arg__elem() {
  p('fixture.dart:172:6 flow_operator_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Cpctrl_1__call {
  int v = 0;
  Cpctrl_1__call operator +(int by) {
    p('fixture.dart:182:27 Cpctrl_1__call.+');
    return Cpctrl_1__call()..v = v + by;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:188:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__call();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:199:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Cpctrl_1__generic {
  int v = 0;
  Cpctrl_1__generic operator +(int by) {
    p('fixture.dart:208:30 Cpctrl_1__generic.+');
    return Cpctrl_1__generic()..v = v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:214:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:221:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__generic();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

class Cpctrl_1__closure {
  int v = 0;
  Cpctrl_1__closure operator +(int by) {
    p('fixture.dart:235:30 Cpctrl_1__closure.+');
    return Cpctrl_1__closure()..v = v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:241:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:244:17 func-lit');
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
    p('fixture.dart:260:28 Cpctrl_1__iface.+');
    return Cpctrl_1__iface()..v = v + by;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:271:7 CtxImplC.run');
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
  p('fixture.dart:283:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Cpctrl_1__field {
  int v = 0;
  Cpctrl_1__field operator +(int by) {
    p('fixture.dart:293:28 Cpctrl_1__field.+');
    return Cpctrl_1__field()..v = v + by;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:302:8 CtxBoxC.run');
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
  p('fixture.dart:314:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Cpctrl_1__elem {
  int v = 0;
  Cpctrl_1__elem operator +(int by) {
    p('fixture.dart:325:27 Cpctrl_1__elem.+');
    return Cpctrl_1__elem()..v = v + by;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:331:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__elem();
  b.v = 20;
  b += a;
  final r = b.v;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:342:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg__call': flow_operator_arg__call, 'flow_operator_arg__generic': flow_operator_arg__generic, 'flow_operator_arg__closure': flow_operator_arg__closure, 'flow_operator_arg__iface': flow_operator_arg__iface, 'flow_operator_arg__field': flow_operator_arg__field, 'flow_operator_arg__elem': flow_operator_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
