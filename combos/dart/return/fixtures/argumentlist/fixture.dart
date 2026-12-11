import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int sum2flow_first__call(int a, int b) {
  p('fixture.dart:13:5 sum2flow_first__call');
  return a + b;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__call(a, b);
  return r;
}

void flow_first__call() {
  p('fixture.dart:27:6 flow_first__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int sum2flow_first__generic(int a, int b) {
  p('fixture.dart:34:5 sum2flow_first__generic');
  return a + b;
}

void flow_first__generic() {
  p('fixture.dart:39:6 flow_first__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__generic(a, b);
  return r;
}

int sum2flow_first__file(int a, int b) {
  p('fixture.dart:56:5 sum2flow_first__file');
  return a + b;
}

void flow_first__file() {
  p('fixture.dart:61:6 flow_first__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_first__pkg() {
  p('fixture.dart:68:6 flow_first__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int sum2flow_first__closure(int a, int b) {
  p('fixture.dart:75:5 sum2flow_first__closure');
  return a + b;
}

void flow_first__closure() {
  p('fixture.dart:80:6 flow_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__closure(a, b);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int sum2flow_first__iface(int a, int b) {
  p('fixture.dart:95:5 sum2flow_first__iface');
  return a + b;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:105:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__iface(a, b);
    return r;
  }
}

void flow_first__iface() {
  p('fixture.dart:115:6 flow_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int sum2flow_first__field(int a, int b) {
  p('fixture.dart:123:5 sum2flow_first__field');
  return a + b;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:131:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__field(a, b);
    this.f = r;
  }
}

void flow_first__field() {
  p('fixture.dart:141:6 flow_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int sum2flow_first__elem(int a, int b) {
  p('fixture.dart:150:5 sum2flow_first__elem');
  return a + b;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__elem(a, b);
  return <int>[r];
}

void flow_first__elem() {
  p('fixture.dart:164:6 flow_first__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int sum2ctrl_1__call(int a, int b) {
  p('fixture.dart:172:5 sum2ctrl_1__call');
  return a + b;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:177:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__call(a, b);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:186:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int sum2ctrl_1__generic(int a, int b) {
  p('fixture.dart:193:5 sum2ctrl_1__generic');
  return a + b;
}

void ctrl_1__generic() {
  p('fixture.dart:198:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:205:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__generic(a, b);
  return r;
}

int sum2ctrl_1__file(int a, int b) {
  p('fixture.dart:215:5 sum2ctrl_1__file');
  return a + b;
}

void ctrl_1__file() {
  p('fixture.dart:220:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:227:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

int sum2ctrl_1__closure(int a, int b) {
  p('fixture.dart:234:5 sum2ctrl_1__closure');
  return a + b;
}

void ctrl_1__closure() {
  p('fixture.dart:239:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:242:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__closure(a, b);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int sum2ctrl_1__iface(int a, int b) {
  p('fixture.dart:254:5 sum2ctrl_1__iface');
  return a + b;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:264:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__iface(a, b);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:274:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int sum2ctrl_1__field(int a, int b) {
  p('fixture.dart:282:5 sum2ctrl_1__field');
  return a + b;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:290:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__field(a, b);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:300:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int sum2ctrl_1__elem(int a, int b) {
  p('fixture.dart:309:5 sum2ctrl_1__elem');
  return a + b;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:314:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__elem(a, b);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:323:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int sum2flow_first__mixin(int a, int b) {
  p('fixture.dart:331:5 sum2flow_first__mixin');
  return a + b;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:337:7 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__mixin(a, b);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_first__mixin() {
  p('fixture.dart:349:6 flow_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int sum2ctrl_1__mixin(int a, int b) {
  p('fixture.dart:357:5 sum2ctrl_1__mixin');
  return a + b;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:363:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__mixin(a, b);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:375:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_first__call': flow_first__call, 'flow_first__generic': flow_first__generic, 'flow_first__file': flow_first__file, 'flow_first__pkg': flow_first__pkg, 'flow_first__closure': flow_first__closure, 'flow_first__iface': flow_first__iface, 'flow_first__field': flow_first__field, 'flow_first__elem': flow_first__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_first__mixin': flow_first__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
