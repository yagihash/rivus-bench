import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__call {
  int m(int a) {
    p('fixture.dart:14:7 Fxflow_null_aware_arg__call.m');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:20:5 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__call();
  final Fxflow_null_aware_arg__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

void flow_null_aware_arg__call() {
  p('fixture.dart:31:6 flow_null_aware_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_arg__generic {
  int m(int a) {
    p('fixture.dart:39:7 Fxflow_null_aware_arg__generic.m');
    return a;
  }
}

void flow_null_aware_arg__generic() {
  p('fixture.dart:45:6 flow_null_aware_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__generic();
  final Fxflow_null_aware_arg__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxflow_null_aware_arg__file {
  int m(int a) {
    p('fixture.dart:65:7 Fxflow_null_aware_arg__file.m');
    return a;
  }
}

void flow_null_aware_arg__file() {
  p('fixture.dart:71:6 flow_null_aware_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_null_aware_arg__pkg() {
  p('fixture.dart:78:6 flow_null_aware_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_arg__closure {
  int m(int a) {
    p('fixture.dart:86:7 Fxflow_null_aware_arg__closure.m');
    return a;
  }
}

void flow_null_aware_arg__closure() {
  p('fixture.dart:92:6 flow_null_aware_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:95:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__closure();
    final Fxflow_null_aware_arg__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_null_aware_arg__iface {
  int m(int a) {
    p('fixture.dart:110:7 Fxflow_null_aware_arg__iface.m');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:121:7 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__iface();
    final Fxflow_null_aware_arg__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

void flow_null_aware_arg__iface() {
  p('fixture.dart:133:6 flow_null_aware_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_null_aware_arg__field {
  int m(int a) {
    p('fixture.dart:142:7 Fxflow_null_aware_arg__field.m');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:151:8 CtxBoxE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__field();
    final Fxflow_null_aware_arg__field? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    this.f = r ?? 0;
  }
}

void flow_null_aware_arg__field() {
  p('fixture.dart:163:6 flow_null_aware_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_null_aware_arg__elem {
  int m(int a) {
    p('fixture.dart:173:7 Fxflow_null_aware_arg__elem.m');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:179:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__elem();
  final Fxflow_null_aware_arg__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return <int>[r ?? 0];
}

void flow_null_aware_arg__elem() {
  p('fixture.dart:190:6 flow_null_aware_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_null_aware_cond__call {
  int m(int a) {
    p('fixture.dart:199:7 Fxflow_null_aware_cond__call.m');
    return a;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:205:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__call();
  final Fxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

void flow_null_aware_cond__call() {
  p('fixture.dart:216:6 flow_null_aware_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__generic {
  int m(int a) {
    p('fixture.dart:224:7 Fxflow_null_aware_cond__generic.m');
    return a;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:230:6 flow_null_aware_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:237:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__generic();
  final Fxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxflow_null_aware_cond__file {
  int m(int a) {
    p('fixture.dart:250:7 Fxflow_null_aware_cond__file.m');
    return a;
  }
}

void flow_null_aware_cond__file() {
  p('fixture.dart:256:6 flow_null_aware_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_null_aware_cond__pkg() {
  p('fixture.dart:263:6 flow_null_aware_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__closure {
  int m(int a) {
    p('fixture.dart:271:7 Fxflow_null_aware_cond__closure.m');
    return a;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:277:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:280:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__closure();
    final Fxflow_null_aware_cond__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_null_aware_cond__iface {
  int m(int a) {
    p('fixture.dart:295:7 Fxflow_null_aware_cond__iface.m');
    return a;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:306:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__iface();
    final Fxflow_null_aware_cond__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:318:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_null_aware_cond__field {
  int m(int a) {
    p('fixture.dart:327:7 Fxflow_null_aware_cond__field.m');
    return a;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__field();
    final Fxflow_null_aware_cond__field? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    this.f = r ?? 0;
  }
}

void flow_null_aware_cond__field() {
  p('fixture.dart:348:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_null_aware_cond__elem {
  int m(int a) {
    p('fixture.dart:358:7 Fxflow_null_aware_cond__elem.m');
    return a;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:364:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__elem();
  final Fxflow_null_aware_cond__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return <int>[r ?? 0];
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:375:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxctrl_1__call {
  int m(int a) {
    p('fixture.dart:384:7 Fxctrl_1__call.m');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:390:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__call();
  final Fxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

void ctrl_1__call() {
  p('fixture.dart:401:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__generic {
  int m(int a) {
    p('fixture.dart:409:7 Fxctrl_1__generic.m');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:415:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:422:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__generic();
  final Fxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxctrl_1__file {
  int m(int a) {
    p('fixture.dart:435:7 Fxctrl_1__file.m');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:441:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:448:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__closure {
  int m(int a) {
    p('fixture.dart:456:7 Fxctrl_1__closure.m');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:462:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:465:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__closure();
    final Fxctrl_1__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__iface {
  int m(int a) {
    p('fixture.dart:480:7 Fxctrl_1__iface.m');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:491:7 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__iface();
    final Fxctrl_1__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:503:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__field {
  int m(int a) {
    p('fixture.dart:512:7 Fxctrl_1__field.m');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:521:8 CtxBoxC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__field();
    final Fxctrl_1__field? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    this.f = r ?? 0;
  }
}

void ctrl_1__field() {
  p('fixture.dart:533:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__elem {
  int m(int a) {
    p('fixture.dart:543:7 Fxctrl_1__elem.m');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:549:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__elem();
  final Fxctrl_1__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return <int>[r ?? 0];
}

void ctrl_1__elem() {
  p('fixture.dart:560:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_null_aware_arg__mixin {
  int m(int a) {
    p('fixture.dart:569:7 Fxflow_null_aware_arg__mixin.m');
    return a;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:576:7 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__mixin();
    final Fxflow_null_aware_arg__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

class CtxHostE with CtxMixinE {}

void flow_null_aware_arg__mixin() {
  p('fixture.dart:590:6 flow_null_aware_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fxflow_null_aware_cond__mixin {
  int m(int a) {
    p('fixture.dart:599:7 Fxflow_null_aware_cond__mixin.m');
    return a;
  }
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:606:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__mixin();
    final Fxflow_null_aware_cond__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

class CtxHostI with CtxMixinI {}

void flow_null_aware_cond__mixin() {
  p('fixture.dart:620:6 flow_null_aware_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__mixin {
  int m(int a) {
    p('fixture.dart:629:7 Fxctrl_1__mixin.m');
    return a;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:636:7 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__mixin();
    final Fxctrl_1__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:650:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__call': flow_null_aware_arg__call, 'flow_null_aware_arg__generic': flow_null_aware_arg__generic, 'flow_null_aware_arg__file': flow_null_aware_arg__file, 'flow_null_aware_arg__pkg': flow_null_aware_arg__pkg, 'flow_null_aware_arg__closure': flow_null_aware_arg__closure, 'flow_null_aware_arg__iface': flow_null_aware_arg__iface, 'flow_null_aware_arg__field': flow_null_aware_arg__field, 'flow_null_aware_arg__elem': flow_null_aware_arg__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__file': flow_null_aware_cond__file, 'flow_null_aware_cond__pkg': flow_null_aware_cond__pkg, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_null_aware_arg__mixin': flow_null_aware_arg__mixin, 'flow_null_aware_cond__mixin': flow_null_aware_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
