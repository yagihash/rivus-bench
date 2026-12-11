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
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

void flow_not__call() {
  p('fixture.dart:21:6 flow_not__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_not__generic() {
  p('fixture.dart:28:6 flow_not__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:35:5 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

void flow_not__file() {
  p('fixture.dart:44:6 flow_not__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_not__pkg() {
  p('fixture.dart:51:6 flow_not__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_not__closure() {
  p('fixture.dart:58:6 flow_not__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    return (r ? 1 : 0) + (s ? 2 : 0);
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:77:7 CtxImplI.run');
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    return (r ? 1 : 0) + (s ? 2 : 0);
  }
}

void flow_not__iface() {
  p('fixture.dart:86:6 flow_not__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxBoxI.run');
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    this.f = (r ? 1 : 0) + (s ? 2 : 0);
  }
}

void flow_not__field() {
  p('fixture.dart:106:6 flow_not__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:115:11 ctxElemI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return <int>[(r ? 1 : 0) + (s ? 2 : 0)];
}

void flow_not__elem() {
  p('fixture.dart:123:6 flow_not__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:131:5 ctxCallC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

void ctrl_1__call() {
  p('fixture.dart:139:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:146:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:153:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

void ctrl_1__file() {
  p('fixture.dart:162:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:169:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:176:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:179:17 func-lit');
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    return (r ? 1 : 0) + (s ? 2 : 0);
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:195:7 CtxImplC.run');
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    return (r ? 1 : 0) + (s ? 2 : 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:204:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:215:8 CtxBoxC.run');
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    this.f = (r ? 1 : 0) + (s ? 2 : 0);
  }
}

void ctrl_1__field() {
  p('fixture.dart:224:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:233:11 ctxElemC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return <int>[(r ? 1 : 0) + (s ? 2 : 0)];
}

void ctrl_1__elem() {
  p('fixture.dart:241:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:250:7 CtxMixinI.run');
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    return (r ? 1 : 0) + (s ? 2 : 0);
  }
}

class CtxHostI with CtxMixinI {}

void flow_not__mixin() {
  p('fixture.dart:261:6 flow_not__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:270:7 CtxMixinC.run');
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    return (r ? 1 : 0) + (s ? 2 : 0);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:281:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_not__call': flow_not__call, 'flow_not__generic': flow_not__generic, 'flow_not__file': flow_not__file, 'flow_not__pkg': flow_not__pkg, 'flow_not__closure': flow_not__closure, 'flow_not__iface': flow_not__iface, 'flow_not__field': flow_not__field, 'flow_not__elem': flow_not__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_not__mixin': flow_not__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
