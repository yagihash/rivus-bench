import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int area2flow_named_h__call({int w = 0, int h = 0}) {
  p('fixture.dart:10:5 area2flow_named_h__call');
  return h + w;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__call(h: a, w: b);
  return r;
}

void flow_named_h__call() {
  p('fixture.dart:24:6 flow_named_h__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int area2flow_named_h__generic({int w = 0, int h = 0}) {
  p('fixture.dart:31:5 area2flow_named_h__generic');
  return h + w;
}

void flow_named_h__generic() {
  p('fixture.dart:36:6 flow_named_h__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__generic(h: a, w: b);
  return r;
}

int area2flow_named_h__closure({int w = 0, int h = 0}) {
  p('fixture.dart:53:5 area2flow_named_h__closure');
  return h + w;
}

void flow_named_h__closure() {
  p('fixture.dart:58:6 flow_named_h__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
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
  p('fixture.dart:73:5 area2flow_named_h__iface');
  return h + w;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:83:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__iface(h: a, w: b);
    return r;
  }
}

void flow_named_h__iface() {
  p('fixture.dart:93:6 flow_named_h__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int area2flow_named_h__field({int w = 0, int h = 0}) {
  p('fixture.dart:101:5 area2flow_named_h__field');
  return h + w;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__field(h: a, w: b);
    this.f = r;
  }
}

void flow_named_h__field() {
  p('fixture.dart:119:6 flow_named_h__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int area2flow_named_h__elem({int w = 0, int h = 0}) {
  p('fixture.dart:128:5 area2flow_named_h__elem');
  return h + w;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:133:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__elem(h: a, w: b);
  return <int>[r];
}

void flow_named_h__elem() {
  p('fixture.dart:142:6 flow_named_h__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int area2ctrl_1__call({int w = 0, int h = 0}) {
  p('fixture.dart:150:5 area2ctrl_1__call');
  return h + w;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:155:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__call(h: a, w: b);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int area2ctrl_1__generic({int w = 0, int h = 0}) {
  p('fixture.dart:171:5 area2ctrl_1__generic');
  return h + w;
}

void ctrl_1__generic() {
  p('fixture.dart:176:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:183:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__generic(h: a, w: b);
  return r;
}

int area2ctrl_1__closure({int w = 0, int h = 0}) {
  p('fixture.dart:193:5 area2ctrl_1__closure');
  return h + w;
}

void ctrl_1__closure() {
  p('fixture.dart:198:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:201:17 func-lit');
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
  p('fixture.dart:213:5 area2ctrl_1__iface');
  return h + w;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:223:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__iface(h: a, w: b);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:233:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int area2ctrl_1__field({int w = 0, int h = 0}) {
  p('fixture.dart:241:5 area2ctrl_1__field');
  return h + w;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:249:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__field(h: a, w: b);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int area2ctrl_1__elem({int w = 0, int h = 0}) {
  p('fixture.dart:268:5 area2ctrl_1__elem');
  return h + w;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:273:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__elem(h: a, w: b);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:282:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__call': flow_named_h__call, 'flow_named_h__generic': flow_named_h__generic, 'flow_named_h__closure': flow_named_h__closure, 'flow_named_h__iface': flow_named_h__iface, 'flow_named_h__field': flow_named_h__field, 'flow_named_h__elem': flow_named_h__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
