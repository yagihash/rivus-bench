import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfnflow_fn_arg_result__call(int a) {
  p('fixture.dart:13:5 idfnflow_fn_arg_result__call');
  return a;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__call(a);
  return r;
}

void flow_fn_arg_result__call() {
  p('fixture.dart:26:6 flow_fn_arg_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int idfnflow_fn_arg_result__generic(int a) {
  p('fixture.dart:33:5 idfnflow_fn_arg_result__generic');
  return a;
}

void flow_fn_arg_result__generic() {
  p('fixture.dart:38:6 flow_fn_arg_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__generic(a);
  return r;
}

int idfnflow_fn_arg_result__file(int a) {
  p('fixture.dart:54:5 idfnflow_fn_arg_result__file');
  return a;
}

void flow_fn_arg_result__file() {
  p('fixture.dart:59:6 flow_fn_arg_result__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_fn_arg_result__pkg() {
  p('fixture.dart:66:6 flow_fn_arg_result__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int idfnflow_fn_arg_result__closure(int a) {
  p('fixture.dart:73:5 idfnflow_fn_arg_result__closure');
  return a;
}

void flow_fn_arg_result__closure() {
  p('fixture.dart:78:6 flow_fn_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int idfnflow_fn_arg_result__iface(int a) {
  p('fixture.dart:92:5 idfnflow_fn_arg_result__iface');
  return a;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:102:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__iface(a);
    return r;
  }
}

void flow_fn_arg_result__iface() {
  p('fixture.dart:111:6 flow_fn_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int idfnflow_fn_arg_result__field(int a) {
  p('fixture.dart:119:5 idfnflow_fn_arg_result__field');
  return a;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__field(a);
    this.f = r;
  }
}

void flow_fn_arg_result__field() {
  p('fixture.dart:136:6 flow_fn_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int idfnflow_fn_arg_result__elem(int a) {
  p('fixture.dart:145:5 idfnflow_fn_arg_result__elem');
  return a;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:150:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__elem(a);
  return <int>[r];
}

void flow_fn_arg_result__elem() {
  p('fixture.dart:158:6 flow_fn_arg_result__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int idfnctrl_1__call(int a) {
  p('fixture.dart:166:5 idfnctrl_1__call');
  return a;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:171:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__call(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:179:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int idfnctrl_1__generic(int a) {
  p('fixture.dart:186:5 idfnctrl_1__generic');
  return a;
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
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__generic(a);
  return r;
}

int idfnctrl_1__file(int a) {
  p('fixture.dart:207:5 idfnctrl_1__file');
  return a;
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

int idfnctrl_1__closure(int a) {
  p('fixture.dart:226:5 idfnctrl_1__closure');
  return a;
}

void ctrl_1__closure() {
  p('fixture.dart:231:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:234:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int idfnctrl_1__iface(int a) {
  p('fixture.dart:245:5 idfnctrl_1__iface');
  return a;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:255:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__iface(a);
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

int idfnctrl_1__field(int a) {
  p('fixture.dart:272:5 idfnctrl_1__field');
  return a;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:280:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__field(a);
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

int idfnctrl_1__elem(int a) {
  p('fixture.dart:298:5 idfnctrl_1__elem');
  return a;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:303:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__elem(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:311:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int idfnflow_fn_arg_result__mixin(int a) {
  p('fixture.dart:319:5 idfnflow_fn_arg_result__mixin');
  return a;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:325:7 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__mixin(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_fn_arg_result__mixin() {
  p('fixture.dart:336:6 flow_fn_arg_result__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int idfnctrl_1__mixin(int a) {
  p('fixture.dart:344:5 idfnctrl_1__mixin');
  return a;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:350:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__mixin(a);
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

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__call': flow_fn_arg_result__call, 'flow_fn_arg_result__generic': flow_fn_arg_result__generic, 'flow_fn_arg_result__file': flow_fn_arg_result__file, 'flow_fn_arg_result__pkg': flow_fn_arg_result__pkg, 'flow_fn_arg_result__closure': flow_fn_arg_result__closure, 'flow_fn_arg_result__iface': flow_fn_arg_result__iface, 'flow_fn_arg_result__field': flow_fn_arg_result__field, 'flow_fn_arg_result__elem': flow_fn_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_fn_arg_result__mixin': flow_fn_arg_result__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
