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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__call(a, b);
  sink(r);
}

void flow_first__call() {
  p('fixture.dart:27:6 flow_first__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int sum2flow_first__generic(int a, int b) {
  p('fixture.dart:33:5 sum2flow_first__generic');
  return a + b;
}

void flow_first__generic() {
  p('fixture.dart:38:6 flow_first__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__generic(a, b);
  sink(r);
}

int sum2flow_first__file(int a, int b) {
  p('fixture.dart:54:5 sum2flow_first__file');
  return a + b;
}

void flow_first__file() {
  p('fixture.dart:59:6 flow_first__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_first__pkg() {
  p('fixture.dart:65:6 flow_first__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int sum2flow_first__closure(int a, int b) {
  p('fixture.dart:71:5 sum2flow_first__closure');
  return a + b;
}

void flow_first__closure() {
  p('fixture.dart:76:6 flow_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__closure(a, b);
    sink(r);
  };
  ctxCl();
}

int sum2flow_first__iface(int a, int b) {
  p('fixture.dart:90:5 sum2flow_first__iface');
  return a + b;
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
    final r = sum2flow_first__iface(a, b);
    sink(r);
  }
}

void flow_first__iface() {
  p('fixture.dart:110:6 flow_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int sum2flow_first__field(int a, int b) {
  p('fixture.dart:117:5 sum2flow_first__field');
  return a + b;
}

class CtxBoxE {
  int f = 0;
}

void flow_first__field() {
  p('fixture.dart:126:6 flow_first__field');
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
  p('fixture.dart:139:5 sum2flow_first__elem');
  return a + b;
}

void flow_first__elem() {
  p('fixture.dart:144:6 flow_first__elem');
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
  p('fixture.dart:156:5 sum2ctrl_1__call');
  return a + b;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:161:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__call(a, b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:170:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int sum2ctrl_1__generic(int a, int b) {
  p('fixture.dart:176:5 sum2ctrl_1__generic');
  return a + b;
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
  final r = sum2ctrl_1__generic(a, b);
  sink(r);
}

int sum2ctrl_1__file(int a, int b) {
  p('fixture.dart:197:5 sum2ctrl_1__file');
  return a + b;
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

int sum2ctrl_1__closure(int a, int b) {
  p('fixture.dart:214:5 sum2ctrl_1__closure');
  return a + b;
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__closure(a, b);
    sink(r);
  };
  ctxCl();
}

int sum2ctrl_1__iface(int a, int b) {
  p('fixture.dart:233:5 sum2ctrl_1__iface');
  return a + b;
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
    final r = sum2ctrl_1__iface(a, b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int sum2ctrl_1__field(int a, int b) {
  p('fixture.dart:260:5 sum2ctrl_1__field');
  return a + b;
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
  final r = sum2ctrl_1__field(a, b);
  sink(r);
}

int sum2ctrl_1__elem(int a, int b) {
  p('fixture.dart:282:5 sum2ctrl_1__elem');
  return a + b;
}

void ctrl_1__elem() {
  p('fixture.dart:287:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__elem(a, b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_first__call': flow_first__call, 'flow_first__generic': flow_first__generic, 'flow_first__file': flow_first__file, 'flow_first__pkg': flow_first__pkg, 'flow_first__closure': flow_first__closure, 'flow_first__iface': flow_first__iface, 'flow_first__field': flow_first__field, 'flow_first__elem': flow_first__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
