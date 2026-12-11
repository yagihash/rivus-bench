import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_implicit_arg_field__call {
  final int n;
  Bxflow_implicit_arg_field__call(this.n);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__call(a).n;
  return r;
}

void flow_implicit_arg_field__call() {
  p('fixture.dart:26:6 flow_implicit_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bxflow_implicit_arg_field__generic {
  final int n;
  Bxflow_implicit_arg_field__generic(this.n);
}

void flow_implicit_arg_field__generic() {
  p('fixture.dart:38:6 flow_implicit_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__generic(a).n;
  return r;
}

class Bxflow_implicit_arg_field__file {
  final int n;
  Bxflow_implicit_arg_field__file(this.n);
}

void flow_implicit_arg_field__file() {
  p('fixture.dart:59:6 flow_implicit_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_implicit_arg_field__pkg() {
  p('fixture.dart:66:6 flow_implicit_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Bxflow_implicit_arg_field__closure {
  final int n;
  Bxflow_implicit_arg_field__closure(this.n);
}

void flow_implicit_arg_field__closure() {
  p('fixture.dart:78:6 flow_implicit_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__closure(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxflow_implicit_arg_field__iface {
  final int n;
  Bxflow_implicit_arg_field__iface(this.n);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:102:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__iface(a).n;
    return r;
  }
}

void flow_implicit_arg_field__iface() {
  p('fixture.dart:111:6 flow_implicit_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxflow_implicit_arg_field__field {
  final int n;
  Bxflow_implicit_arg_field__field(this.n);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__field(a).n;
    this.f = r;
  }
}

void flow_implicit_arg_field__field() {
  p('fixture.dart:136:6 flow_implicit_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxflow_implicit_arg_field__elem {
  final int n;
  Bxflow_implicit_arg_field__elem(this.n);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:150:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__elem(a).n;
  return <int>[r];
}

void flow_implicit_arg_field__elem() {
  p('fixture.dart:158:6 flow_implicit_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxctrl_1__call {
  final int n;
  Bxctrl_1__call(this.n);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:171:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__call(a).n;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:179:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__generic {
  final int n;
  Bxctrl_1__generic(this.n);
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
  final r = Bxctrl_1__generic(a).n;
  return r;
}

class Bxctrl_1__file {
  final int n;
  Bxctrl_1__file(this.n);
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

class Bxctrl_1__closure {
  final int n;
  Bxctrl_1__closure(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:231:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:234:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__closure(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxctrl_1__iface {
  final int n;
  Bxctrl_1__iface(this.n);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:255:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__iface(a).n;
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

class Bxctrl_1__field {
  final int n;
  Bxctrl_1__field(this.n);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:280:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__field(a).n;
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

class Bxctrl_1__elem {
  final int n;
  Bxctrl_1__elem(this.n);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:303:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__elem(a).n;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:311:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxflow_implicit_arg_field__mixin {
  final int n;
  Bxflow_implicit_arg_field__mixin(this.n);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:325:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__mixin(a).n;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_implicit_arg_field__mixin() {
  p('fixture.dart:336:6 flow_implicit_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Bxctrl_1__mixin {
  final int n;
  Bxctrl_1__mixin(this.n);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:350:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__mixin(a).n;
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

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_arg_field__call': flow_implicit_arg_field__call, 'flow_implicit_arg_field__generic': flow_implicit_arg_field__generic, 'flow_implicit_arg_field__file': flow_implicit_arg_field__file, 'flow_implicit_arg_field__pkg': flow_implicit_arg_field__pkg, 'flow_implicit_arg_field__closure': flow_implicit_arg_field__closure, 'flow_implicit_arg_field__iface': flow_implicit_arg_field__iface, 'flow_implicit_arg_field__field': flow_implicit_arg_field__field, 'flow_implicit_arg_field__elem': flow_implicit_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_implicit_arg_field__mixin': flow_implicit_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
