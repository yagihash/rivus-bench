import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rnflow_named_primary_field__call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:16:3 Rnflow_named_primary_field__call.make');
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__call.make(a).x;
  return r;
}

void flow_named_primary_field__call() {
  p('fixture.dart:29:6 flow_named_primary_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Rnflow_named_primary_field__generic.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:39:3 Rnflow_named_primary_field__generic.make');
  }
}

void flow_named_primary_field__generic() {
  p('fixture.dart:44:6 flow_named_primary_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__generic.make(a).x;
  return r;
}

class Rnflow_named_primary_field__file.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:63:3 Rnflow_named_primary_field__file.make');
  }
}

void flow_named_primary_field__file() {
  p('fixture.dart:68:6 flow_named_primary_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_named_primary_field__pkg() {
  p('fixture.dart:75:6 flow_named_primary_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Rnflow_named_primary_field__closure.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:85:3 Rnflow_named_primary_field__closure.make');
  }
}

void flow_named_primary_field__closure() {
  p('fixture.dart:90:6 flow_named_primary_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__closure.make(a).x;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Rnflow_named_primary_field__iface.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:107:3 Rnflow_named_primary_field__iface.make');
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:117:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__iface.make(a).x;
    return r;
  }
}

void flow_named_primary_field__iface() {
  p('fixture.dart:126:6 flow_named_primary_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Rnflow_named_primary_field__field.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:137:3 Rnflow_named_primary_field__field.make');
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__field.make(a).x;
    this.f = r;
  }
}

void flow_named_primary_field__field() {
  p('fixture.dart:154:6 flow_named_primary_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Rnflow_named_primary_field__elem.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:166:3 Rnflow_named_primary_field__elem.make');
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:171:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__elem.make(a).x;
  return <int>[r];
}

void flow_named_primary_field__elem() {
  p('fixture.dart:179:6 flow_named_primary_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Rnctrl_1__call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:190:3 Rnctrl_1__call.make');
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:195:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__call.make(a).x;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:203:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Rnctrl_1__generic.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:213:3 Rnctrl_1__generic.make');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:218:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:225:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__generic.make(a).x;
  return r;
}

class Rnctrl_1__file.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:237:3 Rnctrl_1__file.make');
  }
}

void ctrl_1__file() {
  p('fixture.dart:242:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:249:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Rnctrl_1__closure.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:259:3 Rnctrl_1__closure.make');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:264:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:267:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__closure.make(a).x;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Rnctrl_1__iface.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:281:3 Rnctrl_1__iface.make');
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:291:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__iface.make(a).x;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:300:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Rnctrl_1__field.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:311:3 Rnctrl_1__field.make');
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:319:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__field.make(a).x;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:328:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Rnctrl_1__elem.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:340:3 Rnctrl_1__elem.make');
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:345:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__elem.make(a).x;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:353:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Rnflow_named_primary_field__mixin.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:364:3 Rnflow_named_primary_field__mixin.make');
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:370:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__mixin.make(a).x;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_named_primary_field__mixin() {
  p('fixture.dart:381:6 flow_named_primary_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Rnctrl_1__mixin.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:392:3 Rnctrl_1__mixin.make');
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:398:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__mixin.make(a).x;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:409:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field__call': flow_named_primary_field__call, 'flow_named_primary_field__generic': flow_named_primary_field__generic, 'flow_named_primary_field__file': flow_named_primary_field__file, 'flow_named_primary_field__pkg': flow_named_primary_field__pkg, 'flow_named_primary_field__closure': flow_named_primary_field__closure, 'flow_named_primary_field__iface': flow_named_primary_field__iface, 'flow_named_primary_field__field': flow_named_primary_field__field, 'flow_named_primary_field__elem': flow_named_primary_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_named_primary_field__mixin': flow_named_primary_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
