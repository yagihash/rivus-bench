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
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return r;
}

void flow_index_store__call() {
  p('fixture.dart:24:6 flow_index_store__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_index_store__generic() {
  p('fixture.dart:31:6 flow_index_store__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return r;
}

void flow_index_store__file() {
  p('fixture.dart:50:6 flow_index_store__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_index_store__pkg() {
  p('fixture.dart:57:6 flow_index_store__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_index_store__closure() {
  p('fixture.dart:64:6 flow_index_store__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:86:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    return r;
  }
}

void flow_index_store__iface() {
  p('fixture.dart:98:6 flow_index_store__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    this.f = r;
  }
}

void flow_index_store__field() {
  p('fixture.dart:121:6 flow_index_store__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:130:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return <int>[r];
}

void flow_index_store__elem() {
  p('fixture.dart:141:6 flow_index_store__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return r;
}

void flow_index_select__call() {
  p('fixture.dart:160:6 flow_index_select__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_index_select__generic() {
  p('fixture.dart:167:6 flow_index_select__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:174:5 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return r;
}

void flow_index_select__file() {
  p('fixture.dart:186:6 flow_index_select__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_index_select__pkg() {
  p('fixture.dart:193:6 flow_index_select__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_index_select__closure() {
  p('fixture.dart:200:6 flow_index_select__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:203:17 func-lit');
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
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
    p('fixture.dart:222:7 CtxImplI.run');
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    return r;
  }
}

void flow_index_select__iface() {
  p('fixture.dart:234:6 flow_index_select__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:245:8 CtxBoxI.run');
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    this.f = r;
  }
}

void flow_index_select__field() {
  p('fixture.dart:257:6 flow_index_select__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:266:11 ctxElemI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return <int>[r];
}

void flow_index_select__elem() {
  p('fixture.dart:277:6 flow_index_select__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:285:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:296:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:303:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:310:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:322:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:329:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:336:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:339:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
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
    p('fixture.dart:358:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:370:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:381:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:393:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:402:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:413:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:422:7 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_index_store__mixin() {
  p('fixture.dart:436:6 flow_index_store__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:445:7 CtxMixinI.run');
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_index_select__mixin() {
  p('fixture.dart:459:6 flow_index_select__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:468:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final l = [0, -5];
    l[k & 1] = a;
    final r = l[0];
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:482:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_index_store__call': flow_index_store__call, 'flow_index_store__generic': flow_index_store__generic, 'flow_index_store__file': flow_index_store__file, 'flow_index_store__pkg': flow_index_store__pkg, 'flow_index_store__closure': flow_index_store__closure, 'flow_index_store__iface': flow_index_store__iface, 'flow_index_store__field': flow_index_store__field, 'flow_index_store__elem': flow_index_store__elem, 'flow_index_select__call': flow_index_select__call, 'flow_index_select__generic': flow_index_select__generic, 'flow_index_select__file': flow_index_select__file, 'flow_index_select__pkg': flow_index_select__pkg, 'flow_index_select__closure': flow_index_select__closure, 'flow_index_select__iface': flow_index_select__iface, 'flow_index_select__field': flow_index_select__field, 'flow_index_select__elem': flow_index_select__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_index_store__mixin': flow_index_store__mixin, 'flow_index_select__mixin': flow_index_select__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
