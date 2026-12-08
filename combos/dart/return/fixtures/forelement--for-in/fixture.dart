import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_elem__call() {
  p('fixture.dart:20:6 flow_for_in_elem__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_for_in_elem__generic() {
  p('fixture.dart:27:6 flow_for_in_elem__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_elem__closure() {
  p('fixture.dart:45:6 flow_for_in_elem__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:48:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:66:7 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

void flow_for_in_elem__iface() {
  p('fixture.dart:77:6 flow_for_in_elem__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:88:8 CtxBoxE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    this.f = l.last;
  }
}

void flow_for_in_elem__field() {
  p('fixture.dart:99:6 flow_for_in_elem__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:108:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return <int>[l.last];
}

void flow_for_in_elem__elem() {
  p('fixture.dart:118:6 flow_for_in_elem__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:126:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_cond__call() {
  p('fixture.dart:136:6 flow_for_in_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_for_in_cond__generic() {
  p('fixture.dart:143:6 flow_for_in_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:150:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_cond__closure() {
  p('fixture.dart:161:6 flow_for_in_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:164:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:182:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

void flow_for_in_cond__iface() {
  p('fixture.dart:193:6 flow_for_in_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:204:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    this.f = l.last;
  }
}

void flow_for_in_cond__field() {
  p('fixture.dart:215:6 flow_for_in_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:224:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return <int>[l.last];
}

void flow_for_in_cond__elem() {
  p('fixture.dart:234:6 flow_for_in_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:242:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void ctrl_1__call() {
  p('fixture.dart:252:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:259:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:266:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void ctrl_1__closure() {
  p('fixture.dart:277:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:280:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:298:7 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:309:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:320:8 CtxBoxC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    this.f = l.last;
  }
}

void ctrl_1__field() {
  p('fixture.dart:331:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:340:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return <int>[l.last];
}

void ctrl_1__elem() {
  p('fixture.dart:350:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_in_elem__call': flow_for_in_elem__call, 'flow_for_in_elem__generic': flow_for_in_elem__generic, 'flow_for_in_elem__closure': flow_for_in_elem__closure, 'flow_for_in_elem__iface': flow_for_in_elem__iface, 'flow_for_in_elem__field': flow_for_in_elem__field, 'flow_for_in_elem__elem': flow_for_in_elem__elem, 'flow_for_in_cond__call': flow_for_in_cond__call, 'flow_for_in_cond__generic': flow_for_in_cond__generic, 'flow_for_in_cond__closure': flow_for_in_cond__closure, 'flow_for_in_cond__iface': flow_for_in_cond__iface, 'flow_for_in_cond__field': flow_for_in_cond__field, 'flow_for_in_cond__elem': flow_for_in_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
