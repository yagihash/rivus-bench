import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Csflow_const_arg__call {
  final int n;
  const Csflow_const_arg__call(this.n);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__call(-5).n + a;
  return r;
}

void flow_const_arg__call() {
  p('fixture.dart:26:6 flow_const_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Csflow_const_arg__generic {
  final int n;
  const Csflow_const_arg__generic(this.n);
}

void flow_const_arg__generic() {
  p('fixture.dart:38:6 flow_const_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__generic(-5).n + a;
  return r;
}

class Csflow_const_arg__file {
  final int n;
  const Csflow_const_arg__file(this.n);
}

void flow_const_arg__file() {
  p('fixture.dart:59:6 flow_const_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_const_arg__pkg() {
  p('fixture.dart:66:6 flow_const_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Csflow_const_arg__closure {
  final int n;
  const Csflow_const_arg__closure(this.n);
}

void flow_const_arg__closure() {
  p('fixture.dart:78:6 flow_const_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__closure(-5).n + a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Csflow_const_arg__iface {
  final int n;
  const Csflow_const_arg__iface(this.n);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:102:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__iface(-5).n + a;
    return r;
  }
}

void flow_const_arg__iface() {
  p('fixture.dart:111:6 flow_const_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Csflow_const_arg__field {
  final int n;
  const Csflow_const_arg__field(this.n);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__field(-5).n + a;
    this.f = r;
  }
}

void flow_const_arg__field() {
  p('fixture.dart:136:6 flow_const_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Csflow_const_arg__elem {
  final int n;
  const Csflow_const_arg__elem(this.n);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:150:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__elem(-5).n + a;
  return <int>[r];
}

void flow_const_arg__elem() {
  p('fixture.dart:158:6 flow_const_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Csctrl_1__call {
  final int n;
  const Csctrl_1__call(this.n);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:171:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__call(-5).n + a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:179:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Csctrl_1__generic {
  final int n;
  const Csctrl_1__generic(this.n);
}

void ctrl_1__generic() {
  p('fixture.dart:191:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:198:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__generic(-5).n + a;
  return r;
}

class Csctrl_1__file {
  final int n;
  const Csctrl_1__file(this.n);
}

void ctrl_1__file() {
  p('fixture.dart:212:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:219:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Csctrl_1__closure {
  final int n;
  const Csctrl_1__closure(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:231:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:234:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__closure(-5).n + a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Csctrl_1__iface {
  final int n;
  const Csctrl_1__iface(this.n);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:255:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__iface(-5).n + a;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:264:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Csctrl_1__field {
  final int n;
  const Csctrl_1__field(this.n);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:280:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__field(-5).n + a;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:289:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Csctrl_1__elem {
  final int n;
  const Csctrl_1__elem(this.n);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:303:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__elem(-5).n + a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:311:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Csflow_const_arg__mixin {
  final int n;
  const Csflow_const_arg__mixin(this.n);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:325:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__mixin(-5).n + a;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_const_arg__mixin() {
  p('fixture.dart:336:6 flow_const_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Csctrl_1__mixin {
  final int n;
  const Csctrl_1__mixin(this.n);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:350:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__mixin(-5).n + a;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:361:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg__call': flow_const_arg__call, 'flow_const_arg__generic': flow_const_arg__generic, 'flow_const_arg__file': flow_const_arg__file, 'flow_const_arg__pkg': flow_const_arg__pkg, 'flow_const_arg__closure': flow_const_arg__closure, 'flow_const_arg__iface': flow_const_arg__iface, 'flow_const_arg__field': flow_const_arg__field, 'flow_const_arg__elem': flow_const_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_const_arg__mixin': flow_const_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
