import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

void flow_spread_all__call() {
  p('fixture.dart:22:6 flow_spread_all__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_spread_all__generic() {
  p('fixture.dart:29:6 flow_spread_all__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

void flow_spread_all__file() {
  p('fixture.dart:46:6 flow_spread_all__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_spread_all__pkg() {
  p('fixture.dart:53:6 flow_spread_all__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_spread_all__closure() {
  p('fixture.dart:60:6 flow_spread_all__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    return l[0] + l[1];
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:80:7 CtxImplE.run');
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    return l[0] + l[1];
  }
}

void flow_spread_all__iface() {
  p('fixture.dart:90:6 flow_spread_all__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:101:8 CtxBoxE.run');
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    this.f = l[0] + l[1];
  }
}

void flow_spread_all__field() {
  p('fixture.dart:111:6 flow_spread_all__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:120:11 ctxElemE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  return <int>[l[0] + l[1]];
}

void flow_spread_all__elem() {
  p('fixture.dart:129:6 flow_spread_all__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:137:5 ctxCallC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

void ctrl_1__call() {
  p('fixture.dart:146:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:153:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:160:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

void ctrl_1__file() {
  p('fixture.dart:170:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:177:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:184:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:187:17 func-lit');
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    return l[0] + l[1];
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:204:7 CtxImplC.run');
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    return l[0] + l[1];
  }
}

void ctrl_1__iface() {
  p('fixture.dart:214:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:225:8 CtxBoxC.run');
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    this.f = l[0] + l[1];
  }
}

void ctrl_1__field() {
  p('fixture.dart:235:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:244:11 ctxElemC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  return <int>[l[0] + l[1]];
}

void ctrl_1__elem() {
  p('fixture.dart:253:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:262:7 CtxMixinE.run');
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    return l[0] + l[1];
  }
}

class CtxHostE with CtxMixinE {}

void flow_spread_all__mixin() {
  p('fixture.dart:274:6 flow_spread_all__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:283:7 CtxMixinC.run');
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    return l[0] + l[1];
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:295:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_spread_all__call': flow_spread_all__call, 'flow_spread_all__generic': flow_spread_all__generic, 'flow_spread_all__file': flow_spread_all__file, 'flow_spread_all__pkg': flow_spread_all__pkg, 'flow_spread_all__closure': flow_spread_all__closure, 'flow_spread_all__iface': flow_spread_all__iface, 'flow_spread_all__field': flow_spread_all__field, 'flow_spread_all__elem': flow_spread_all__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_spread_all__mixin': flow_spread_all__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
