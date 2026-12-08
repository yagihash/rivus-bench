import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return l[0];
}

void flow_for_pattern_bind__call() {
  p('fixture.dart:18:6 flow_for_pattern_bind__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_for_pattern_bind__generic() {
  p('fixture.dart:25:6 flow_for_pattern_bind__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:32:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return l[0];
}

void flow_for_pattern_bind__closure() {
  p('fixture.dart:41:6 flow_for_pattern_bind__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:44:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    return l[0];
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:60:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    return l[0];
  }
}

void flow_for_pattern_bind__iface() {
  p('fixture.dart:69:6 flow_for_pattern_bind__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:80:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    this.f = l[0];
  }
}

void flow_for_pattern_bind__field() {
  p('fixture.dart:89:6 flow_for_pattern_bind__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:98:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return <int>[l[0]];
}

void flow_for_pattern_bind__elem() {
  p('fixture.dart:106:6 flow_for_pattern_bind__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:114:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return l[0];
}

void ctrl_1__call() {
  p('fixture.dart:122:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:129:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:136:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return l[0];
}

void ctrl_1__closure() {
  p('fixture.dart:145:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:148:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    return l[0];
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:164:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    return l[0];
  }
}

void ctrl_1__iface() {
  p('fixture.dart:173:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:184:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    this.f = l[0];
  }
}

void ctrl_1__field() {
  p('fixture.dart:193:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:202:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return <int>[l[0]];
}

void ctrl_1__elem() {
  p('fixture.dart:210:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_pattern_bind__call': flow_for_pattern_bind__call, 'flow_for_pattern_bind__generic': flow_for_pattern_bind__generic, 'flow_for_pattern_bind__closure': flow_for_pattern_bind__closure, 'flow_for_pattern_bind__iface': flow_for_pattern_bind__iface, 'flow_for_pattern_bind__field': flow_for_pattern_bind__field, 'flow_for_pattern_bind__elem': flow_for_pattern_bind__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
