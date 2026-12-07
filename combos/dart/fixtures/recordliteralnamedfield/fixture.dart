import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

void flow_named_x__call() {
  p('fixture.dart:19:6 flow_named_x__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_named_x__generic() {
  p('fixture.dart:25:6 flow_named_x__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:31:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

void flow_named_x__closure() {
  p('fixture.dart:41:6 flow_named_x__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:44:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = (x: a, y: b);
    sink(r.x * 2 + r.y);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:60:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = (x: a, y: b);
    sink(r.x * 2 + r.y);
  }
}

void flow_named_x__iface() {
  p('fixture.dart:70:6 flow_named_x__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_named_x__field() {
  p('fixture.dart:81:6 flow_named_x__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

void flow_named_x__elem() {
  p('fixture.dart:94:6 flow_named_x__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:106:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

void ctrl_1__call() {
  p('fixture.dart:115:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:121:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:127:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

void ctrl_1__closure() {
  p('fixture.dart:137:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:140:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = (x: a, y: b);
    sink(r.x * 2 + r.y);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:156:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = (x: a, y: b);
    sink(r.x * 2 + r.y);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:166:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:177:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

void ctrl_1__elem() {
  p('fixture.dart:190:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (x: a, y: b);
  sink(r.x * 2 + r.y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_x__call': flow_named_x__call, 'flow_named_x__generic': flow_named_x__generic, 'flow_named_x__closure': flow_named_x__closure, 'flow_named_x__iface': flow_named_x__iface, 'flow_named_x__field': flow_named_x__field, 'flow_named_x__elem': flow_named_x__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
