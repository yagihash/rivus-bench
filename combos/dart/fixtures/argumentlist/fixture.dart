import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int sum2flow_first__call(int a, int b) {
  p('fixture.dart:10:5 sum2flow_first__call');
  return a + b;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__call(a, b);
  sink(r);
}

void flow_first__call() {
  p('fixture.dart:24:6 flow_first__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int sum2flow_first__generic(int a, int b) {
  p('fixture.dart:30:5 sum2flow_first__generic');
  return a + b;
}

void flow_first__generic() {
  p('fixture.dart:35:6 flow_first__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__generic(a, b);
  sink(r);
}

int sum2flow_first__closure(int a, int b) {
  p('fixture.dart:51:5 sum2flow_first__closure');
  return a + b;
}

void flow_first__closure() {
  p('fixture.dart:56:6 flow_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__closure(a, b);
    sink(r);
  };
  ctxCl();
}

int sum2flow_first__iface(int a, int b) {
  p('fixture.dart:70:5 sum2flow_first__iface');
  return a + b;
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
    final r = sum2flow_first__iface(a, b);
    sink(r);
  }
}

void flow_first__iface() {
  p('fixture.dart:90:6 flow_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int sum2flow_first__field(int a, int b) {
  p('fixture.dart:97:5 sum2flow_first__field');
  return a + b;
}

class CtxBoxE {
  int f = 0;
}

void flow_first__field() {
  p('fixture.dart:106:6 flow_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__field(a, b);
  sink(r);
}

int sum2flow_first__elem(int a, int b) {
  p('fixture.dart:119:5 sum2flow_first__elem');
  return a + b;
}

void flow_first__elem() {
  p('fixture.dart:124:6 flow_first__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__elem(a, b);
  sink(r);
}

int sum2ctrl_1__call(int a, int b) {
  p('fixture.dart:136:5 sum2ctrl_1__call');
  return a + b;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:141:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__call(a, b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:150:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int sum2ctrl_1__generic(int a, int b) {
  p('fixture.dart:156:5 sum2ctrl_1__generic');
  return a + b;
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
  final r = sum2ctrl_1__generic(a, b);
  sink(r);
}

int sum2ctrl_1__closure(int a, int b) {
  p('fixture.dart:177:5 sum2ctrl_1__closure');
  return a + b;
}

void ctrl_1__closure() {
  p('fixture.dart:182:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:185:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__closure(a, b);
    sink(r);
  };
  ctxCl();
}

int sum2ctrl_1__iface(int a, int b) {
  p('fixture.dart:196:5 sum2ctrl_1__iface');
  return a + b;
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
    final r = sum2ctrl_1__iface(a, b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:216:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int sum2ctrl_1__field(int a, int b) {
  p('fixture.dart:223:5 sum2ctrl_1__field');
  return a + b;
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
  final r = sum2ctrl_1__field(a, b);
  sink(r);
}

int sum2ctrl_1__elem(int a, int b) {
  p('fixture.dart:245:5 sum2ctrl_1__elem');
  return a + b;
}

void ctrl_1__elem() {
  p('fixture.dart:250:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__elem(a, b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_first__call': flow_first__call, 'flow_first__generic': flow_first__generic, 'flow_first__closure': flow_first__closure, 'flow_first__iface': flow_first__iface, 'flow_first__field': flow_first__field, 'flow_first__elem': flow_first__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
