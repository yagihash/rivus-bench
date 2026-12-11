import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int area2flow_named_h__call({int w = 0, int h = 0}) {
  p('fixture.dart:13:5 area2flow_named_h__call');
  return h + w;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__call(h: a, w: b);
  return r;
}

void flow_named_h__call() {
  p('fixture.dart:27:6 flow_named_h__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int area2flow_named_h__generic({int w = 0, int h = 0}) {
  p('fixture.dart:34:5 area2flow_named_h__generic');
  return h + w;
}

void flow_named_h__generic() {
  p('fixture.dart:39:6 flow_named_h__generic');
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
  final r = area2flow_named_h__generic(h: a, w: b);
  return r;
}

int area2flow_named_h__file({int w = 0, int h = 0}) {
  p('fixture.dart:56:5 area2flow_named_h__file');
  return h + w;
}

void flow_named_h__file() {
  p('fixture.dart:61:6 flow_named_h__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_named_h__pkg() {
  p('fixture.dart:68:6 flow_named_h__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int area2flow_named_h__closure({int w = 0, int h = 0}) {
  p('fixture.dart:75:5 area2flow_named_h__closure');
  return h + w;
}

void flow_named_h__closure() {
  p('fixture.dart:80:6 flow_named_h__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__closure(h: a, w: b);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int area2flow_named_h__iface({int w = 0, int h = 0}) {
  p('fixture.dart:95:5 area2flow_named_h__iface');
  return h + w;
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
    final r = area2flow_named_h__iface(h: a, w: b);
    return r;
  }
}

void flow_named_h__iface() {
  p('fixture.dart:115:6 flow_named_h__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int area2flow_named_h__field({int w = 0, int h = 0}) {
  p('fixture.dart:123:5 area2flow_named_h__field');
  return h + w;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:131:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__field(h: a, w: b);
    this.f = r;
  }
}

void flow_named_h__field() {
  p('fixture.dart:141:6 flow_named_h__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int area2flow_named_h__elem({int w = 0, int h = 0}) {
  p('fixture.dart:150:5 area2flow_named_h__elem');
  return h + w;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__elem(h: a, w: b);
  return <int>[r];
}

void flow_named_h__elem() {
  p('fixture.dart:164:6 flow_named_h__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int area2ctrl_1__call({int w = 0, int h = 0}) {
  p('fixture.dart:172:5 area2ctrl_1__call');
  return h + w;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:177:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__call(h: a, w: b);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:186:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int area2ctrl_1__generic({int w = 0, int h = 0}) {
  p('fixture.dart:193:5 area2ctrl_1__generic');
  return h + w;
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
  final r = area2ctrl_1__generic(h: a, w: b);
  return r;
}

int area2ctrl_1__file({int w = 0, int h = 0}) {
  p('fixture.dart:215:5 area2ctrl_1__file');
  return h + w;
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

int area2ctrl_1__closure({int w = 0, int h = 0}) {
  p('fixture.dart:234:5 area2ctrl_1__closure');
  return h + w;
}

void ctrl_1__closure() {
  p('fixture.dart:239:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:242:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__closure(h: a, w: b);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int area2ctrl_1__iface({int w = 0, int h = 0}) {
  p('fixture.dart:254:5 area2ctrl_1__iface');
  return h + w;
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
    final r = area2ctrl_1__iface(h: a, w: b);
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

int area2ctrl_1__field({int w = 0, int h = 0}) {
  p('fixture.dart:282:5 area2ctrl_1__field');
  return h + w;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:290:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__field(h: a, w: b);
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

int area2ctrl_1__elem({int w = 0, int h = 0}) {
  p('fixture.dart:309:5 area2ctrl_1__elem');
  return h + w;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:314:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__elem(h: a, w: b);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:323:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int area2flow_named_h__mixin({int w = 0, int h = 0}) {
  p('fixture.dart:331:5 area2flow_named_h__mixin');
  return h + w;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:337:7 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__mixin(h: a, w: b);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_named_h__mixin() {
  p('fixture.dart:349:6 flow_named_h__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int area2ctrl_1__mixin({int w = 0, int h = 0}) {
  p('fixture.dart:357:5 area2ctrl_1__mixin');
  return h + w;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:363:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__mixin(h: a, w: b);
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

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__call': flow_named_h__call, 'flow_named_h__generic': flow_named_h__generic, 'flow_named_h__file': flow_named_h__file, 'flow_named_h__pkg': flow_named_h__pkg, 'flow_named_h__closure': flow_named_h__closure, 'flow_named_h__iface': flow_named_h__iface, 'flow_named_h__field': flow_named_h__field, 'flow_named_h__elem': flow_named_h__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_named_h__mixin': flow_named_h__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
