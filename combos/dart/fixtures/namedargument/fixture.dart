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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__call(h: a, w: b);
  sink(r);
}

void flow_named_h__call() {
  p('fixture.dart:27:6 flow_named_h__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int area2flow_named_h__generic({int w = 0, int h = 0}) {
  p('fixture.dart:33:5 area2flow_named_h__generic');
  return h + w;
}

void flow_named_h__generic() {
  p('fixture.dart:38:6 flow_named_h__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__generic(h: a, w: b);
  sink(r);
}

int area2flow_named_h__file({int w = 0, int h = 0}) {
  p('fixture.dart:54:5 area2flow_named_h__file');
  return h + w;
}

void flow_named_h__file() {
  p('fixture.dart:59:6 flow_named_h__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_named_h__pkg() {
  p('fixture.dart:65:6 flow_named_h__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int area2flow_named_h__closure({int w = 0, int h = 0}) {
  p('fixture.dart:71:5 area2flow_named_h__closure');
  return h + w;
}

void flow_named_h__closure() {
  p('fixture.dart:76:6 flow_named_h__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__closure(h: a, w: b);
    sink(r);
  };
  ctxCl();
}

int area2flow_named_h__iface({int w = 0, int h = 0}) {
  p('fixture.dart:90:5 area2flow_named_h__iface');
  return h + w;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:100:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__iface(h: a, w: b);
    sink(r);
  }
}

void flow_named_h__iface() {
  p('fixture.dart:110:6 flow_named_h__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int area2flow_named_h__field({int w = 0, int h = 0}) {
  p('fixture.dart:117:5 area2flow_named_h__field');
  return h + w;
}

class CtxBoxE {
  int f = 0;
}

void flow_named_h__field() {
  p('fixture.dart:126:6 flow_named_h__field');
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
  p('fixture.dart:139:5 area2flow_named_h__elem');
  return h + w;
}

void flow_named_h__elem() {
  p('fixture.dart:144:6 flow_named_h__elem');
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
  p('fixture.dart:156:5 area2ctrl_1__call');
  return h + w;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:161:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__call(h: a, w: b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:170:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int area2ctrl_1__generic({int w = 0, int h = 0}) {
  p('fixture.dart:176:5 area2ctrl_1__generic');
  return h + w;
}

void ctrl_1__generic() {
  p('fixture.dart:181:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:187:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__generic(h: a, w: b);
  sink(r);
}

int area2ctrl_1__file({int w = 0, int h = 0}) {
  p('fixture.dart:197:5 area2ctrl_1__file');
  return h + w;
}

void ctrl_1__file() {
  p('fixture.dart:202:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:208:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int area2ctrl_1__closure({int w = 0, int h = 0}) {
  p('fixture.dart:214:5 area2ctrl_1__closure');
  return h + w;
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__closure(h: a, w: b);
    sink(r);
  };
  ctxCl();
}

int area2ctrl_1__iface({int w = 0, int h = 0}) {
  p('fixture.dart:233:5 area2ctrl_1__iface');
  return h + w;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:243:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__iface(h: a, w: b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int area2ctrl_1__field({int w = 0, int h = 0}) {
  p('fixture.dart:260:5 area2ctrl_1__field');
  return h + w;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:269:6 ctrl_1__field');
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
  p('fixture.dart:282:5 area2ctrl_1__elem');
  return h + w;
}

void ctrl_1__elem() {
  p('fixture.dart:287:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__elem(h: a, w: b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__call': flow_named_h__call, 'flow_named_h__generic': flow_named_h__generic, 'flow_named_h__file': flow_named_h__file, 'flow_named_h__pkg': flow_named_h__pkg, 'flow_named_h__closure': flow_named_h__closure, 'flow_named_h__iface': flow_named_h__iface, 'flow_named_h__field': flow_named_h__field, 'flow_named_h__elem': flow_named_h__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
