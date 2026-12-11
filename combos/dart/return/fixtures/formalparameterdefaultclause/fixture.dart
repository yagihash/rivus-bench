import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int growflow_default_kept_arg__call(int x, [int y = -5]) {
  p('fixture.dart:13:5 growflow_default_kept_arg__call');
  return x + y;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__call(a);
  final r2 = growflow_default_kept_arg__call(-5, b);
  final r = r1 + r2;
  return r;
}

void flow_default_kept_arg__call() {
  p('fixture.dart:29:6 flow_default_kept_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int growflow_default_kept_arg__generic(int x, [int y = -5]) {
  p('fixture.dart:36:5 growflow_default_kept_arg__generic');
  return x + y;
}

void flow_default_kept_arg__generic() {
  p('fixture.dart:41:6 flow_default_kept_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__generic(a);
  final r2 = growflow_default_kept_arg__generic(-5, b);
  final r = r1 + r2;
  return r;
}

int growflow_default_kept_arg__file(int x, [int y = -5]) {
  p('fixture.dart:60:5 growflow_default_kept_arg__file');
  return x + y;
}

void flow_default_kept_arg__file() {
  p('fixture.dart:65:6 flow_default_kept_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_default_kept_arg__pkg() {
  p('fixture.dart:72:6 flow_default_kept_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int growflow_default_kept_arg__closure(int x, [int y = -5]) {
  p('fixture.dart:79:5 growflow_default_kept_arg__closure');
  return x + y;
}

void flow_default_kept_arg__closure() {
  p('fixture.dart:84:6 flow_default_kept_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__closure(a);
    final r2 = growflow_default_kept_arg__closure(-5, b);
    final r = r1 + r2;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int growflow_default_kept_arg__iface(int x, [int y = -5]) {
  p('fixture.dart:101:5 growflow_default_kept_arg__iface');
  return x + y;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:111:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__iface(a);
    final r2 = growflow_default_kept_arg__iface(-5, b);
    final r = r1 + r2;
    return r;
  }
}

void flow_default_kept_arg__iface() {
  p('fixture.dart:123:6 flow_default_kept_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int growflow_default_kept_arg__field(int x, [int y = -5]) {
  p('fixture.dart:131:5 growflow_default_kept_arg__field');
  return x + y;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:139:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__field(a);
    final r2 = growflow_default_kept_arg__field(-5, b);
    final r = r1 + r2;
    this.f = r;
  }
}

void flow_default_kept_arg__field() {
  p('fixture.dart:151:6 flow_default_kept_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int growflow_default_kept_arg__elem(int x, [int y = -5]) {
  p('fixture.dart:160:5 growflow_default_kept_arg__elem');
  return x + y;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:165:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__elem(a);
  final r2 = growflow_default_kept_arg__elem(-5, b);
  final r = r1 + r2;
  return <int>[r];
}

void flow_default_kept_arg__elem() {
  p('fixture.dart:176:6 flow_default_kept_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int growctrl_1__call(int x, [int y = -5]) {
  p('fixture.dart:184:5 growctrl_1__call');
  return x + y;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:189:5 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__call(a);
  final r2 = growctrl_1__call(-5, b);
  final r = r1 + r2;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:200:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int growctrl_1__generic(int x, [int y = -5]) {
  p('fixture.dart:207:5 growctrl_1__generic');
  return x + y;
}

void ctrl_1__generic() {
  p('fixture.dart:212:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:219:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__generic(a);
  final r2 = growctrl_1__generic(-5, b);
  final r = r1 + r2;
  return r;
}

int growctrl_1__file(int x, [int y = -5]) {
  p('fixture.dart:231:5 growctrl_1__file');
  return x + y;
}

void ctrl_1__file() {
  p('fixture.dart:236:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:243:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

int growctrl_1__closure(int x, [int y = -5]) {
  p('fixture.dart:250:5 growctrl_1__closure');
  return x + y;
}

void ctrl_1__closure() {
  p('fixture.dart:255:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:258:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__closure(a);
    final r2 = growctrl_1__closure(-5, b);
    final r = r1 + r2;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int growctrl_1__iface(int x, [int y = -5]) {
  p('fixture.dart:272:5 growctrl_1__iface');
  return x + y;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:282:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__iface(a);
    final r2 = growctrl_1__iface(-5, b);
    final r = r1 + r2;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:294:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int growctrl_1__field(int x, [int y = -5]) {
  p('fixture.dart:302:5 growctrl_1__field');
  return x + y;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:310:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__field(a);
    final r2 = growctrl_1__field(-5, b);
    final r = r1 + r2;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:322:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int growctrl_1__elem(int x, [int y = -5]) {
  p('fixture.dart:331:5 growctrl_1__elem');
  return x + y;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:336:11 ctxElemC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__elem(a);
  final r2 = growctrl_1__elem(-5, b);
  final r = r1 + r2;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:347:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int growflow_default_kept_arg__mixin(int x, [int y = -5]) {
  p('fixture.dart:355:5 growflow_default_kept_arg__mixin');
  return x + y;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:361:7 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__mixin(a);
    final r2 = growflow_default_kept_arg__mixin(-5, b);
    final r = r1 + r2;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_default_kept_arg__mixin() {
  p('fixture.dart:375:6 flow_default_kept_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int growctrl_1__mixin(int x, [int y = -5]) {
  p('fixture.dart:383:5 growctrl_1__mixin');
  return x + y;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:389:7 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__mixin(a);
    final r2 = growctrl_1__mixin(-5, b);
    final r = r1 + r2;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:403:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__call': flow_default_kept_arg__call, 'flow_default_kept_arg__generic': flow_default_kept_arg__generic, 'flow_default_kept_arg__file': flow_default_kept_arg__file, 'flow_default_kept_arg__pkg': flow_default_kept_arg__pkg, 'flow_default_kept_arg__closure': flow_default_kept_arg__closure, 'flow_default_kept_arg__iface': flow_default_kept_arg__iface, 'flow_default_kept_arg__field': flow_default_kept_arg__field, 'flow_default_kept_arg__elem': flow_default_kept_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_default_kept_arg__mixin': flow_default_kept_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
