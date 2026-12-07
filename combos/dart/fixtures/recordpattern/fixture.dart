import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void flow_recpat_named__call() {
  p('fixture.dart:18:6 flow_recpat_named__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_recpat_named__generic() {
  p('fixture.dart:24:6 flow_recpat_named__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:30:6 ctxGenE');
  final int ctxSrc = ctxP;
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void flow_recpat_named__closure() {
  p('fixture.dart:39:6 flow_recpat_named__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:42:17 func-lit');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    sink(b);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:57:8 CtxImplE.run');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    sink(b);
  }
}

void flow_recpat_named__iface() {
  p('fixture.dart:66:6 flow_recpat_named__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_recpat_named__field() {
  p('fixture.dart:77:6 flow_recpat_named__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void flow_recpat_named__elem() {
  p('fixture.dart:89:6 flow_recpat_named__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:100:6 ctxCallC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

void ctrl_1__call() {
  p('fixture.dart:108:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:114:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:120:6 ctxGenC');
  final int ctxSrc = ctxP;
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

void ctrl_1__closure() {
  p('fixture.dart:129:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:132:17 func-lit');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    sink(b);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:147:8 CtxImplC.run');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    sink(b);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:156:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:167:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

void ctrl_1__elem() {
  p('fixture.dart:179:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_recpat_named__call': flow_recpat_named__call, 'flow_recpat_named__generic': flow_recpat_named__generic, 'flow_recpat_named__closure': flow_recpat_named__closure, 'flow_recpat_named__iface': flow_recpat_named__iface, 'flow_recpat_named__field': flow_recpat_named__field, 'flow_recpat_named__elem': flow_recpat_named__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
