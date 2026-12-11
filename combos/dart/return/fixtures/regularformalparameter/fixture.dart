import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int twiceflow_regular_arg_param__call(x) {
  p('fixture.dart:13:5 twiceflow_regular_arg_param__call');
  return x + x;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__call(a);
  return r;
}

void flow_regular_arg_param__call() {
  p('fixture.dart:26:6 flow_regular_arg_param__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int twiceflow_regular_arg_param__generic(x) {
  p('fixture.dart:33:5 twiceflow_regular_arg_param__generic');
  return x + x;
}

void flow_regular_arg_param__generic() {
  p('fixture.dart:38:6 flow_regular_arg_param__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__generic(a);
  return r;
}

int twiceflow_regular_arg_param__file(x) {
  p('fixture.dart:54:5 twiceflow_regular_arg_param__file');
  return x + x;
}

void flow_regular_arg_param__file() {
  p('fixture.dart:59:6 flow_regular_arg_param__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_regular_arg_param__pkg() {
  p('fixture.dart:66:6 flow_regular_arg_param__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int twiceflow_regular_arg_param__closure(x) {
  p('fixture.dart:73:5 twiceflow_regular_arg_param__closure');
  return x + x;
}

void flow_regular_arg_param__closure() {
  p('fixture.dart:78:6 flow_regular_arg_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int twiceflow_regular_arg_param__iface(x) {
  p('fixture.dart:92:5 twiceflow_regular_arg_param__iface');
  return x + x;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:102:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__iface(a);
    return r;
  }
}

void flow_regular_arg_param__iface() {
  p('fixture.dart:111:6 flow_regular_arg_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int twiceflow_regular_arg_param__field(x) {
  p('fixture.dart:119:5 twiceflow_regular_arg_param__field');
  return x + x;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__field(a);
    this.f = r;
  }
}

void flow_regular_arg_param__field() {
  p('fixture.dart:136:6 flow_regular_arg_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int twiceflow_regular_arg_param__elem(x) {
  p('fixture.dart:145:5 twiceflow_regular_arg_param__elem');
  return x + x;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:150:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__elem(a);
  return <int>[r];
}

void flow_regular_arg_param__elem() {
  p('fixture.dart:158:6 flow_regular_arg_param__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int twicectrl_1__call(x) {
  p('fixture.dart:166:5 twicectrl_1__call');
  return x + x;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:171:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__call(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:179:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int twicectrl_1__generic(x) {
  p('fixture.dart:186:5 twicectrl_1__generic');
  return x + x;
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
  final r = twicectrl_1__generic(a);
  return r;
}

int twicectrl_1__file(x) {
  p('fixture.dart:207:5 twicectrl_1__file');
  return x + x;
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

int twicectrl_1__closure(x) {
  p('fixture.dart:226:5 twicectrl_1__closure');
  return x + x;
}

void ctrl_1__closure() {
  p('fixture.dart:231:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:234:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int twicectrl_1__iface(x) {
  p('fixture.dart:245:5 twicectrl_1__iface');
  return x + x;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:255:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__iface(a);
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

int twicectrl_1__field(x) {
  p('fixture.dart:272:5 twicectrl_1__field');
  return x + x;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:280:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__field(a);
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

int twicectrl_1__elem(x) {
  p('fixture.dart:298:5 twicectrl_1__elem');
  return x + x;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:303:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__elem(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:311:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int twiceflow_regular_arg_param__mixin(x) {
  p('fixture.dart:319:5 twiceflow_regular_arg_param__mixin');
  return x + x;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:325:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__mixin(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_regular_arg_param__mixin() {
  p('fixture.dart:336:6 flow_regular_arg_param__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int twicectrl_1__mixin(x) {
  p('fixture.dart:344:5 twicectrl_1__mixin');
  return x + x;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:350:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__mixin(a);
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

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param__call': flow_regular_arg_param__call, 'flow_regular_arg_param__generic': flow_regular_arg_param__generic, 'flow_regular_arg_param__file': flow_regular_arg_param__file, 'flow_regular_arg_param__pkg': flow_regular_arg_param__pkg, 'flow_regular_arg_param__closure': flow_regular_arg_param__closure, 'flow_regular_arg_param__iface': flow_regular_arg_param__iface, 'flow_regular_arg_param__field': flow_regular_arg_param__field, 'flow_regular_arg_param__elem': flow_regular_arg_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_regular_arg_param__mixin': flow_regular_arg_param__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
