import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__call(int v, int w, int c) {
  p('fixture.dart:13:5 fflow_return_early__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__call(a, b, c);
  return r;
}

void flow_return_early__call() {
  p('fixture.dart:31:6 flow_return_early__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int fflow_return_early__generic(int v, int w, int c) {
  p('fixture.dart:38:5 fflow_return_early__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__generic() {
  p('fixture.dart:46:6 flow_return_early__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__generic(a, b, c);
  return r;
}

int fflow_return_early__file(int v, int w, int c) {
  p('fixture.dart:64:5 fflow_return_early__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__file() {
  p('fixture.dart:72:6 flow_return_early__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_return_early__pkg() {
  p('fixture.dart:79:6 flow_return_early__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int fflow_return_early__closure(int v, int w, int c) {
  p('fixture.dart:86:5 fflow_return_early__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__closure() {
  p('fixture.dart:94:6 flow_return_early__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__closure(a, b, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int fflow_return_early__iface(int v, int w, int c) {
  p('fixture.dart:110:5 fflow_return_early__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:123:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__iface(a, b, c);
    return r;
  }
}

void flow_return_early__iface() {
  p('fixture.dart:134:6 flow_return_early__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int fflow_return_early__field(int v, int w, int c) {
  p('fixture.dart:142:5 fflow_return_early__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:153:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__field(a, b, c);
    this.f = r;
  }
}

void flow_return_early__field() {
  p('fixture.dart:164:6 flow_return_early__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int fflow_return_early__elem(int v, int w, int c) {
  p('fixture.dart:173:5 fflow_return_early__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:181:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__elem(a, b, c);
  return <int>[r];
}

void flow_return_early__elem() {
  p('fixture.dart:191:6 flow_return_early__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int fflow_return_cond__call(int v, int w, int c) {
  p('fixture.dart:199:5 fflow_return_cond__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:207:5 ctxCallI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__call(a, b, c);
  return r;
}

void flow_return_cond__call() {
  p('fixture.dart:217:6 flow_return_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

int fflow_return_cond__generic(int v, int w, int c) {
  p('fixture.dart:224:5 fflow_return_cond__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__generic() {
  p('fixture.dart:232:6 flow_return_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:239:5 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__generic(a, b, c);
  return r;
}

int fflow_return_cond__file(int v, int w, int c) {
  p('fixture.dart:250:5 fflow_return_cond__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__file() {
  p('fixture.dart:258:6 flow_return_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_return_cond__pkg() {
  p('fixture.dart:265:6 flow_return_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

int fflow_return_cond__closure(int v, int w, int c) {
  p('fixture.dart:272:5 fflow_return_cond__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__closure() {
  p('fixture.dart:280:6 flow_return_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:283:17 func-lit');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__closure(a, b, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int fflow_return_cond__iface(int v, int w, int c) {
  p('fixture.dart:296:5 fflow_return_cond__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:309:7 CtxImplI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__iface(a, b, c);
    return r;
  }
}

void flow_return_cond__iface() {
  p('fixture.dart:320:6 flow_return_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int fflow_return_cond__field(int v, int w, int c) {
  p('fixture.dart:328:5 fflow_return_cond__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:339:8 CtxBoxI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__field(a, b, c);
    this.f = r;
  }
}

void flow_return_cond__field() {
  p('fixture.dart:350:6 flow_return_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int fflow_return_cond__elem(int v, int w, int c) {
  p('fixture.dart:359:5 fflow_return_cond__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:367:11 ctxElemI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__elem(a, b, c);
  return <int>[r];
}

void flow_return_cond__elem() {
  p('fixture.dart:377:6 flow_return_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int fctrl_1__call(int v, int w, int c) {
  p('fixture.dart:385:5 fctrl_1__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:393:5 ctxCallC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__call(a, b, c);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:403:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int fctrl_1__generic(int v, int w, int c) {
  p('fixture.dart:410:5 fctrl_1__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__generic() {
  p('fixture.dart:418:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:425:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__generic(a, b, c);
  return r;
}

int fctrl_1__file(int v, int w, int c) {
  p('fixture.dart:436:5 fctrl_1__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__file() {
  p('fixture.dart:444:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:451:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

int fctrl_1__closure(int v, int w, int c) {
  p('fixture.dart:458:5 fctrl_1__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__closure() {
  p('fixture.dart:466:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:469:17 func-lit');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__closure(a, b, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int fctrl_1__iface(int v, int w, int c) {
  p('fixture.dart:482:5 fctrl_1__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:495:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__iface(a, b, c);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:506:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int fctrl_1__field(int v, int w, int c) {
  p('fixture.dart:514:5 fctrl_1__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:525:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__field(a, b, c);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:536:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int fctrl_1__elem(int v, int w, int c) {
  p('fixture.dart:545:5 fctrl_1__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:553:11 ctxElemC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__elem(a, b, c);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:563:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int fflow_return_early__mixin(int v, int w, int c) {
  p('fixture.dart:571:5 fflow_return_early__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:580:7 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__mixin(a, b, c);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_return_early__mixin() {
  p('fixture.dart:593:6 flow_return_early__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int fflow_return_cond__mixin(int v, int w, int c) {
  p('fixture.dart:601:5 fflow_return_cond__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:610:7 CtxMixinI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__mixin(a, b, c);
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_return_cond__mixin() {
  p('fixture.dart:623:6 flow_return_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int fctrl_1__mixin(int v, int w, int c) {
  p('fixture.dart:631:5 fctrl_1__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:640:7 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__mixin(a, b, c);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:653:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__call': flow_return_early__call, 'flow_return_early__generic': flow_return_early__generic, 'flow_return_early__file': flow_return_early__file, 'flow_return_early__pkg': flow_return_early__pkg, 'flow_return_early__closure': flow_return_early__closure, 'flow_return_early__iface': flow_return_early__iface, 'flow_return_early__field': flow_return_early__field, 'flow_return_early__elem': flow_return_early__elem, 'flow_return_cond__call': flow_return_cond__call, 'flow_return_cond__generic': flow_return_cond__generic, 'flow_return_cond__file': flow_return_cond__file, 'flow_return_cond__pkg': flow_return_cond__pkg, 'flow_return_cond__closure': flow_return_cond__closure, 'flow_return_cond__iface': flow_return_cond__iface, 'flow_return_cond__field': flow_return_cond__field, 'flow_return_cond__elem': flow_return_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_return_early__mixin': flow_return_early__mixin, 'flow_return_cond__mixin': flow_return_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
