import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

T sameg<T>(T v) {
  p('fixture.dart:13:3 sameg');
  return v;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

void flow_ref_call__call() {
  p('fixture.dart:27:6 flow_ref_call__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_ref_call__generic() {
  p('fixture.dart:34:6 flow_ref_call__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

void flow_ref_call__file() {
  p('fixture.dart:51:6 flow_ref_call__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_ref_call__pkg() {
  p('fixture.dart:58:6 flow_ref_call__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_ref_call__closure() {
  p('fixture.dart:65:6 flow_ref_call__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:68:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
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
    p('fixture.dart:85:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    return r;
  }
}

void flow_ref_call__iface() {
  p('fixture.dart:95:6 flow_ref_call__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:106:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    this.f = r;
  }
}

void flow_ref_call__field() {
  p('fixture.dart:116:6 flow_ref_call__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:125:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  return <int>[r];
}

void flow_ref_call__elem() {
  p('fixture.dart:134:6 flow_ref_call__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:142:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:151:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:158:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:165:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:175:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:182:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:189:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:192:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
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
    p('fixture.dart:209:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:219:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:230:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:240:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:249:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:258:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:267:7 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_ref_call__mixin() {
  p('fixture.dart:279:6 flow_ref_call__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:288:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:300:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ref_call__call': flow_ref_call__call, 'flow_ref_call__generic': flow_ref_call__generic, 'flow_ref_call__file': flow_ref_call__file, 'flow_ref_call__pkg': flow_ref_call__pkg, 'flow_ref_call__closure': flow_ref_call__closure, 'flow_ref_call__iface': flow_ref_call__iface, 'flow_ref_call__field': flow_ref_call__field, 'flow_ref_call__elem': flow_ref_call__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_ref_call__mixin': flow_ref_call__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
