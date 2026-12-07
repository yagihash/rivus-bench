import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_elem__call() {
  p('fixture.dart:20:6 flow_for_in_elem__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_for_in_elem__generic() {
  p('fixture.dart:26:6 flow_for_in_elem__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:32:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_elem__closure() {
  p('fixture.dart:43:6 flow_for_in_elem__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:46:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:63:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

void flow_for_in_elem__iface() {
  p('fixture.dart:74:6 flow_for_in_elem__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_for_in_elem__field() {
  p('fixture.dart:85:6 flow_for_in_elem__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_elem__elem() {
  p('fixture.dart:99:6 flow_for_in_elem__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:112:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_cond__call() {
  p('fixture.dart:122:6 flow_for_in_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_for_in_cond__generic() {
  p('fixture.dart:128:6 flow_for_in_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:134:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_cond__closure() {
  p('fixture.dart:145:6 flow_for_in_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:148:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:165:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

void flow_for_in_cond__iface() {
  p('fixture.dart:176:6 flow_for_in_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_for_in_cond__field() {
  p('fixture.dart:187:6 flow_for_in_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_cond__elem() {
  p('fixture.dart:201:6 flow_for_in_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:214:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctrl_1__call() {
  p('fixture.dart:224:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:230:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:236:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctrl_1__closure() {
  p('fixture.dart:247:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:250:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:267:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:278:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:289:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctrl_1__elem() {
  p('fixture.dart:303:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_in_elem__call': flow_for_in_elem__call, 'flow_for_in_elem__generic': flow_for_in_elem__generic, 'flow_for_in_elem__closure': flow_for_in_elem__closure, 'flow_for_in_elem__iface': flow_for_in_elem__iface, 'flow_for_in_elem__field': flow_for_in_elem__field, 'flow_for_in_elem__elem': flow_for_in_elem__elem, 'flow_for_in_cond__call': flow_for_in_cond__call, 'flow_for_in_cond__generic': flow_for_in_cond__generic, 'flow_for_in_cond__closure': flow_for_in_cond__closure, 'flow_for_in_cond__iface': flow_for_in_cond__iface, 'flow_for_in_cond__field': flow_for_in_cond__field, 'flow_for_in_cond__elem': flow_for_in_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
