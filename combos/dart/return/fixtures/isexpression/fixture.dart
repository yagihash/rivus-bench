import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallI(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

void flow_type_test__call() {
  p('fixture.dart:22:6 flow_type_test__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_type_test__generic() {
  p('fixture.dart:29:6 flow_type_test__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

void flow_type_test__file() {
  p('fixture.dart:46:6 flow_type_test__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_type_test__pkg() {
  p('fixture.dart:53:6 flow_type_test__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_type_test__closure() {
  p('fixture.dart:60:6 flow_type_test__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final u = 30;
    final Object o1 = ctxSrc >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:80:7 CtxImplI.run');
    final u = 30;
    final Object o1 = ctxSrc >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
  }
}

void flow_type_test__iface() {
  p('fixture.dart:90:6 flow_type_test__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:101:8 CtxBoxI.run');
    final u = 30;
    final Object o1 = ctxSrc >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    this.f = r;
  }
}

void flow_type_test__field() {
  p('fixture.dart:111:6 flow_type_test__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:120:11 ctxElemI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return <int>[r];
}

void flow_type_test__elem() {
  p('fixture.dart:129:6 flow_type_test__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:137:5 ctxCallC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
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
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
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
    final u = ctxSrc;
    final Object o1 = 10 >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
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
    final u = ctxSrc;
    final Object o1 = 10 >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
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
    final u = ctxSrc;
    final Object o1 = 10 >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    this.f = r;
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
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:253:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:262:7 CtxMixinI.run');
    final u = 30;
    final Object o1 = ctxSrc >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_type_test__mixin() {
  p('fixture.dart:274:6 flow_type_test__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:283:7 CtxMixinC.run');
    final u = ctxSrc;
    final Object o1 = 10 >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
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

final Map<String, dynamic Function()> flowVariants = {'flow_type_test__call': flow_type_test__call, 'flow_type_test__generic': flow_type_test__generic, 'flow_type_test__file': flow_type_test__file, 'flow_type_test__pkg': flow_type_test__pkg, 'flow_type_test__closure': flow_type_test__closure, 'flow_type_test__iface': flow_type_test__iface, 'flow_type_test__field': flow_type_test__field, 'flow_type_test__elem': flow_type_test__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_type_test__mixin': flow_type_test__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
