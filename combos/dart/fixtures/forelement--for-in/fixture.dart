import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_elem__call() {
  p('fixture.dart:23:6 flow_for_in_elem__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_for_in_elem__generic() {
  p('fixture.dart:29:6 flow_for_in_elem__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_elem__file() {
  p('fixture.dart:46:6 flow_for_in_elem__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_for_in_elem__pkg() {
  p('fixture.dart:52:6 flow_for_in_elem__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_for_in_elem__closure() {
  p('fixture.dart:58:6 flow_for_in_elem__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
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
    p('fixture.dart:78:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

void flow_for_in_elem__iface() {
  p('fixture.dart:89:6 flow_for_in_elem__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_for_in_elem__field() {
  p('fixture.dart:100:6 flow_for_in_elem__field');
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
  p('fixture.dart:114:6 flow_for_in_elem__elem');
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
  p('fixture.dart:127:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_cond__call() {
  p('fixture.dart:137:6 flow_for_in_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_for_in_cond__generic() {
  p('fixture.dart:143:6 flow_for_in_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:149:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_cond__file() {
  p('fixture.dart:160:6 flow_for_in_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_for_in_cond__pkg() {
  p('fixture.dart:166:6 flow_for_in_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_for_in_cond__closure() {
  p('fixture.dart:172:6 flow_for_in_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:175:17 func-lit');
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
    p('fixture.dart:192:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

void flow_for_in_cond__iface() {
  p('fixture.dart:203:6 flow_for_in_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_for_in_cond__field() {
  p('fixture.dart:214:6 flow_for_in_cond__field');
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
  p('fixture.dart:228:6 flow_for_in_cond__elem');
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
  p('fixture.dart:241:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctrl_1__call() {
  p('fixture.dart:251:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:257:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:263:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctrl_1__file() {
  p('fixture.dart:274:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:280:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:286:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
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
    p('fixture.dart:306:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:317:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:328:6 ctrl_1__field');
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
  p('fixture.dart:342:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_for_in_elem__call': flow_for_in_elem__call, 'flow_for_in_elem__generic': flow_for_in_elem__generic, 'flow_for_in_elem__file': flow_for_in_elem__file, 'flow_for_in_elem__pkg': flow_for_in_elem__pkg, 'flow_for_in_elem__closure': flow_for_in_elem__closure, 'flow_for_in_elem__iface': flow_for_in_elem__iface, 'flow_for_in_elem__field': flow_for_in_elem__field, 'flow_for_in_elem__elem': flow_for_in_elem__elem, 'flow_for_in_cond__call': flow_for_in_cond__call, 'flow_for_in_cond__generic': flow_for_in_cond__generic, 'flow_for_in_cond__file': flow_for_in_cond__file, 'flow_for_in_cond__pkg': flow_for_in_cond__pkg, 'flow_for_in_cond__closure': flow_for_in_cond__closure, 'flow_for_in_cond__iface': flow_for_in_cond__iface, 'flow_for_in_cond__field': flow_for_in_cond__field, 'flow_for_in_cond__elem': flow_for_in_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
