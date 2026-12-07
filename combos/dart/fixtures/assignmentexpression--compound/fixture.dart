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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__call();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

void flow_operator_arg__call() {
  p('fixture.dart:29:6 flow_operator_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Cpflow_operator_arg__generic {
  int v = 0;
  Cpflow_operator_arg__generic operator +(int by) {
    p('fixture.dart:37:41 Cpflow_operator_arg__generic.+');
    return Cpflow_operator_arg__generic()..v = v + by;
  }
}

void flow_operator_arg__generic() {
  p('fixture.dart:43:6 flow_operator_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__generic();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpflow_operator_arg__closure {
  int v = 0;
  Cpflow_operator_arg__closure operator +(int by) {
    p('fixture.dart:63:41 Cpflow_operator_arg__closure.+');
    return Cpflow_operator_arg__closure()..v = v + by;
  }
}

void flow_operator_arg__closure() {
  p('fixture.dart:69:6 flow_operator_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__closure();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  };
  ctxCl();
}

class Cpflow_operator_arg__iface {
  int v = 0;
  Cpflow_operator_arg__iface operator +(int by) {
    p('fixture.dart:87:39 Cpflow_operator_arg__iface.+');
    return Cpflow_operator_arg__iface()..v = v + by;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:98:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__iface();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  }
}

void flow_operator_arg__iface() {
  p('fixture.dart:110:6 flow_operator_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Cpflow_operator_arg__field {
  int v = 0;
  Cpflow_operator_arg__field operator +(int by) {
    p('fixture.dart:119:39 Cpflow_operator_arg__field.+');
    return Cpflow_operator_arg__field()..v = v + by;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_operator_arg__field() {
  p('fixture.dart:129:6 flow_operator_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__field();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpflow_operator_arg__elem {
  int v = 0;
  Cpflow_operator_arg__elem operator +(int by) {
    p('fixture.dart:146:38 Cpflow_operator_arg__elem.+');
    return Cpflow_operator_arg__elem()..v = v + by;
  }
}

void flow_operator_arg__elem() {
  p('fixture.dart:152:6 flow_operator_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__elem();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpctrl_1__call {
  int v = 0;
  Cpctrl_1__call operator +(int by) {
    p('fixture.dart:168:27 Cpctrl_1__call.+');
    return Cpctrl_1__call()..v = v + by;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:174:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__call();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:185:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Cpctrl_1__generic {
  int v = 0;
  Cpctrl_1__generic operator +(int by) {
    p('fixture.dart:193:30 Cpctrl_1__generic.+');
    return Cpctrl_1__generic()..v = v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:199:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:205:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__generic();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpctrl_1__closure {
  int v = 0;
  Cpctrl_1__closure operator +(int by) {
    p('fixture.dart:219:30 Cpctrl_1__closure.+');
    return Cpctrl_1__closure()..v = v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:225:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:228:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__closure();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  };
  ctxCl();
}

class Cpctrl_1__iface {
  int v = 0;
  Cpctrl_1__iface operator +(int by) {
    p('fixture.dart:243:28 Cpctrl_1__iface.+');
    return Cpctrl_1__iface()..v = v + by;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:254:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__iface();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:266:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Cpctrl_1__field {
  int v = 0;
  Cpctrl_1__field operator +(int by) {
    p('fixture.dart:275:28 Cpctrl_1__field.+');
    return Cpctrl_1__field()..v = v + by;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:285:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__field();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpctrl_1__elem {
  int v = 0;
  Cpctrl_1__elem operator +(int by) {
    p('fixture.dart:302:27 Cpctrl_1__elem.+');
    return Cpctrl_1__elem()..v = v + by;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:308:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__elem();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg__call': flow_operator_arg__call, 'flow_operator_arg__generic': flow_operator_arg__generic, 'flow_operator_arg__closure': flow_operator_arg__closure, 'flow_operator_arg__iface': flow_operator_arg__iface, 'flow_operator_arg__field': flow_operator_arg__field, 'flow_operator_arg__elem': flow_operator_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
