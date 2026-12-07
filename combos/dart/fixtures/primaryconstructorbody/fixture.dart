import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Qbflow_body_init_field__call(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:13:3 Qbflow_body_init_field__call');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__call(a).y;
  sink(r);
}

void flow_body_init_field__call() {
  p('fixture.dart:26:6 flow_body_init_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Qbflow_body_init_field__generic(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:35:3 Qbflow_body_init_field__generic');
  }
}

void flow_body_init_field__generic() {
  p('fixture.dart:40:6 flow_body_init_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__generic(a).y;
  sink(r);
}

class Qbflow_body_init_field__closure(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:58:3 Qbflow_body_init_field__closure');
  }
}

void flow_body_init_field__closure() {
  p('fixture.dart:63:6 flow_body_init_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:66:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__closure(a).y;
    sink(r);
  };
  ctxCl();
}

class Qbflow_body_init_field__iface(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:79:3 Qbflow_body_init_field__iface');
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:89:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__iface(a).y;
    sink(r);
  }
}

void flow_body_init_field__iface() {
  p('fixture.dart:98:6 flow_body_init_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Qbflow_body_init_field__field(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:108:3 Qbflow_body_init_field__field');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_body_init_field__field() {
  p('fixture.dart:117:6 flow_body_init_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__field(a).y;
  sink(r);
}

class Qbflow_body_init_field__elem(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:132:3 Qbflow_body_init_field__elem');
  }
}

void flow_body_init_field__elem() {
  p('fixture.dart:137:6 flow_body_init_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__elem(a).y;
  sink(r);
}

class Qbctrl_1__call(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:151:3 Qbctrl_1__call');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:156:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__call(a).y;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Qbctrl_1__generic(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:173:3 Qbctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:178:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:184:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__generic(a).y;
  sink(r);
}

class Qbctrl_1__closure(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:196:3 Qbctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:201:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:204:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__closure(a).y;
    sink(r);
  };
  ctxCl();
}

class Qbctrl_1__iface(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:217:3 Qbctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:227:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__iface(a).y;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:236:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Qbctrl_1__field(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:246:3 Qbctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:255:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__field(a).y;
  sink(r);
}

class Qbctrl_1__elem(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:270:3 Qbctrl_1__elem');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:275:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__elem(a).y;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_init_field__call': flow_body_init_field__call, 'flow_body_init_field__generic': flow_body_init_field__generic, 'flow_body_init_field__closure': flow_body_init_field__closure, 'flow_body_init_field__iface': flow_body_init_field__iface, 'flow_body_init_field__field': flow_body_init_field__field, 'flow_body_init_field__elem': flow_body_init_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
