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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__call(h: a, w: b);
  sink(r);
}

void flow_named_h__call() {
  p('fixture.dart:24:6 flow_named_h__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int area2flow_named_h__generic({int w = 0, int h = 0}) {
  p('fixture.dart:30:5 area2flow_named_h__generic');
  return h + w;
}

void flow_named_h__generic() {
  p('fixture.dart:35:6 flow_named_h__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__generic(h: a, w: b);
  sink(r);
}

int area2flow_named_h__closure({int w = 0, int h = 0}) {
  p('fixture.dart:51:5 area2flow_named_h__closure');
  return h + w;
}

void flow_named_h__closure() {
  p('fixture.dart:56:6 flow_named_h__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__closure(h: a, w: b);
    sink(r);
  };
  ctxCl();
}

int area2flow_named_h__iface({int w = 0, int h = 0}) {
  p('fixture.dart:70:5 area2flow_named_h__iface');
  return h + w;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:80:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__iface(h: a, w: b);
    sink(r);
  }
}

void flow_named_h__iface() {
  p('fixture.dart:90:6 flow_named_h__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int area2flow_named_h__field({int w = 0, int h = 0}) {
  p('fixture.dart:97:5 area2flow_named_h__field');
  return h + w;
}

class CtxBoxE {
  int f = 0;
}

void flow_named_h__field() {
  p('fixture.dart:106:6 flow_named_h__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__field(h: a, w: b);
  sink(r);
}

int area2flow_named_h__elem({int w = 0, int h = 0}) {
  p('fixture.dart:119:5 area2flow_named_h__elem');
  return h + w;
}

void flow_named_h__elem() {
  p('fixture.dart:124:6 flow_named_h__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__elem(h: a, w: b);
  sink(r);
}

int area2ctrl_1__call({int w = 0, int h = 0}) {
  p('fixture.dart:136:5 area2ctrl_1__call');
  return h + w;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:141:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__call(h: a, w: b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:150:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int area2ctrl_1__generic({int w = 0, int h = 0}) {
  p('fixture.dart:156:5 area2ctrl_1__generic');
  return h + w;
}

void ctrl_1__generic() {
  p('fixture.dart:161:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:167:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__generic(h: a, w: b);
  sink(r);
}

int area2ctrl_1__closure({int w = 0, int h = 0}) {
  p('fixture.dart:177:5 area2ctrl_1__closure');
  return h + w;
}

void ctrl_1__closure() {
  p('fixture.dart:182:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:185:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__closure(h: a, w: b);
    sink(r);
  };
  ctxCl();
}

int area2ctrl_1__iface({int w = 0, int h = 0}) {
  p('fixture.dart:196:5 area2ctrl_1__iface');
  return h + w;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:206:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__iface(h: a, w: b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:216:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int area2ctrl_1__field({int w = 0, int h = 0}) {
  p('fixture.dart:223:5 area2ctrl_1__field');
  return h + w;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:232:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__field(h: a, w: b);
  sink(r);
}

int area2ctrl_1__elem({int w = 0, int h = 0}) {
  p('fixture.dart:245:5 area2ctrl_1__elem');
  return h + w;
}

void ctrl_1__elem() {
  p('fixture.dart:250:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__elem(h: a, w: b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__call': flow_named_h__call, 'flow_named_h__generic': flow_named_h__generic, 'flow_named_h__closure': flow_named_h__closure, 'flow_named_h__iface': flow_named_h__iface, 'flow_named_h__field': flow_named_h__field, 'flow_named_h__elem': flow_named_h__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
