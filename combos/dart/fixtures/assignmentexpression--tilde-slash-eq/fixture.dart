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
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void flow_old_left__call() {
  p('fixture.dart:22:6 flow_old_left__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_old_left__generic() {
  p('fixture.dart:28:6 flow_old_left__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void flow_old_left__file() {
  p('fixture.dart:44:6 flow_old_left__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_old_left__pkg() {
  p('fixture.dart:50:6 flow_old_left__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_old_left__closure() {
  p('fixture.dart:56:6 flow_old_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 30;
    num x = ctxSrc;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:75:8 CtxImplE.run');
    final u = 30;
    num x = ctxSrc;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

void flow_old_left__iface() {
  p('fixture.dart:85:6 flow_old_left__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_old_left__field() {
  p('fixture.dart:96:6 flow_old_left__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void flow_old_left__elem() {
  p('fixture.dart:109:6 flow_old_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:121:6 ctxCallC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void ctrl_1__call() {
  p('fixture.dart:130:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:136:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:142:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void ctrl_1__file() {
  p('fixture.dart:152:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:158:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:164:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:167:17 func-lit');
    final u = ctxSrc;
    num x = 10;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxImplC.run');
    final u = ctxSrc;
    num x = 10;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:193:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:204:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void ctrl_1__elem() {
  p('fixture.dart:217:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:230:8 CtxMixinE.run');
    final u = 30;
    num x = ctxSrc;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

class CtxHostE with CtxMixinE {}

void flow_old_left__mixin() {
  p('fixture.dart:242:6 flow_old_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:250:8 CtxMixinC.run');
    final u = ctxSrc;
    num x = 10;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:262:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_left__call': flow_old_left__call, 'flow_old_left__generic': flow_old_left__generic, 'flow_old_left__file': flow_old_left__file, 'flow_old_left__pkg': flow_old_left__pkg, 'flow_old_left__closure': flow_old_left__closure, 'flow_old_left__iface': flow_old_left__iface, 'flow_old_left__field': flow_old_left__field, 'flow_old_left__elem': flow_old_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_old_left__mixin': flow_old_left__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
