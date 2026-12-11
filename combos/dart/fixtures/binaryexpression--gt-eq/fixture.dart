import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallI(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallI');
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void flow_left__call() {
  p('fixture.dart:20:6 flow_left__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_left__generic() {
  p('fixture.dart:26:6 flow_left__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:32:6 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void flow_left__file() {
  p('fixture.dart:40:6 flow_left__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_left__pkg() {
  p('fixture.dart:46:6 flow_left__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_left__closure() {
  p('fixture.dart:52:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:55:17 func-lit');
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
    p('fixture.dart:69:8 CtxImplI.run');
    final u = 30;
    final r = ctxSrc >= 20;
    sink(r ? 1 : 0);
  }
}

void flow_left__iface() {
  p('fixture.dart:77:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_left__field() {
  p('fixture.dart:88:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void flow_left__elem() {
  p('fixture.dart:99:6 flow_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:109:6 ctxCallC');
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

void ctrl_1__call() {
  p('fixture.dart:116:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:122:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:128:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

void ctrl_1__file() {
  p('fixture.dart:136:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:142:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:148:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:151:17 func-lit');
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
    p('fixture.dart:165:8 CtxImplC.run');
    final u = ctxSrc;
    final r = 10 >= 20;
    sink(r ? 1 : 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:173:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:184:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

void ctrl_1__elem() {
  p('fixture.dart:195:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:206:8 CtxMixinI.run');
    final u = 30;
    final r = ctxSrc >= 20;
    sink(r ? 1 : 0);
  }
}

class CtxHostI with CtxMixinI {}

void flow_left__mixin() {
  p('fixture.dart:216:6 flow_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:224:8 CtxMixinC.run');
    final u = ctxSrc;
    final r = 10 >= 20;
    sink(r ? 1 : 0);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:234:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_left__mixin': flow_left__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
