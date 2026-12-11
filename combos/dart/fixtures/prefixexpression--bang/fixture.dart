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
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void flow_not__call() {
  p('fixture.dart:21:6 flow_not__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_not__generic() {
  p('fixture.dart:27:6 flow_not__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:33:6 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void flow_not__file() {
  p('fixture.dart:42:6 flow_not__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_not__pkg() {
  p('fixture.dart:48:6 flow_not__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_not__closure() {
  p('fixture.dart:54:6 flow_not__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:72:8 CtxImplI.run');
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  }
}

void flow_not__iface() {
  p('fixture.dart:81:6 flow_not__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_not__field() {
  p('fixture.dart:92:6 flow_not__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void flow_not__elem() {
  p('fixture.dart:104:6 flow_not__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:115:6 ctxCallC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctrl_1__call() {
  p('fixture.dart:123:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:129:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:135:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctrl_1__file() {
  p('fixture.dart:144:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:150:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:156:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:159:17 func-lit');
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:174:8 CtxImplC.run');
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  }
}

void ctrl_1__iface() {
  p('fixture.dart:183:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:194:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctrl_1__elem() {
  p('fixture.dart:206:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:218:8 CtxMixinI.run');
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  }
}

class CtxHostI with CtxMixinI {}

void flow_not__mixin() {
  p('fixture.dart:229:6 flow_not__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:237:8 CtxMixinC.run');
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:248:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_not__call': flow_not__call, 'flow_not__generic': flow_not__generic, 'flow_not__file': flow_not__file, 'flow_not__pkg': flow_not__pkg, 'flow_not__closure': flow_not__closure, 'flow_not__iface': flow_not__iface, 'flow_not__field': flow_not__field, 'flow_not__elem': flow_not__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_not__mixin': flow_not__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
