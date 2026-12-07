import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallI(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallI');
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void flow_left__call() {
  p('fixture.dart:17:6 flow_left__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_left__generic() {
  p('fixture.dart:23:6 flow_left__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:29:6 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void flow_left__closure() {
  p('fixture.dart:37:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:40:17 func-lit');
    final u = 30;
    final r = ctxSrc >= 20;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:54:8 CtxImplI.run');
    final u = 30;
    final r = ctxSrc >= 20;
    sink(r ? 1 : 0);
  }
}

void flow_left__iface() {
  p('fixture.dart:62:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_left__field() {
  p('fixture.dart:73:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void flow_left__elem() {
  p('fixture.dart:84:6 flow_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:94:6 ctxCallC');
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

void ctrl_1__call() {
  p('fixture.dart:101:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:107:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:113:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

void ctrl_1__closure() {
  p('fixture.dart:121:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:124:17 func-lit');
    final u = ctxSrc;
    final r = 10 >= 20;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:138:8 CtxImplC.run');
    final u = ctxSrc;
    final r = 10 >= 20;
    sink(r ? 1 : 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:146:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:157:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

void ctrl_1__elem() {
  p('fixture.dart:168:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
