import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frr_try__call(int a, int b, int e, int c) {
  p('fixture.dart:13:5 gflow_frr_try__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:28:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__call(a, b, e, c);
  return r;
}

void flow_frr_try__call() {
  p('fixture.dart:39:6 flow_frr_try__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int gflow_frr_try__generic(int a, int b, int e, int c) {
  p('fixture.dart:46:5 gflow_frr_try__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__generic() {
  p('fixture.dart:61:6 flow_frr_try__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:68:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__generic(a, b, e, c);
  return r;
}

int gflow_frr_try__file(int a, int b, int e, int c) {
  p('fixture.dart:80:5 gflow_frr_try__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__file() {
  p('fixture.dart:95:6 flow_frr_try__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_frr_try__pkg() {
  p('fixture.dart:102:6 flow_frr_try__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int gflow_frr_try__closure(int a, int b, int e, int c) {
  p('fixture.dart:109:5 gflow_frr_try__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__closure() {
  p('fixture.dart:124:6 flow_frr_try__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:127:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__closure(a, b, e, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int gflow_frr_try__iface(int a, int b, int e, int c) {
  p('fixture.dart:141:5 gflow_frr_try__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:161:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__iface(a, b, e, c);
    return r;
  }
}

void flow_frr_try__iface() {
  p('fixture.dart:173:6 flow_frr_try__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gflow_frr_try__field(int a, int b, int e, int c) {
  p('fixture.dart:181:5 gflow_frr_try__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:199:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__field(a, b, e, c);
    this.f = r;
  }
}

void flow_frr_try__field() {
  p('fixture.dart:211:6 flow_frr_try__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gflow_frr_try__elem(int a, int b, int e, int c) {
  p('fixture.dart:220:5 gflow_frr_try__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:235:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__elem(a, b, e, c);
  return <int>[r];
}

void flow_frr_try__elem() {
  p('fixture.dart:246:6 flow_frr_try__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gflow_frr_cond__call(int a, int b, int e, int c) {
  p('fixture.dart:254:5 gflow_frr_cond__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:269:5 ctxCallI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__call(a, b, e, c);
  return r;
}

void flow_frr_cond__call() {
  p('fixture.dart:280:6 flow_frr_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

int gflow_frr_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:287:5 gflow_frr_cond__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__generic() {
  p('fixture.dart:302:6 flow_frr_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:309:5 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__generic(a, b, e, c);
  return r;
}

int gflow_frr_cond__file(int a, int b, int e, int c) {
  p('fixture.dart:321:5 gflow_frr_cond__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__file() {
  p('fixture.dart:336:6 flow_frr_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_frr_cond__pkg() {
  p('fixture.dart:343:6 flow_frr_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

int gflow_frr_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:350:5 gflow_frr_cond__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__closure() {
  p('fixture.dart:365:6 flow_frr_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:368:17 func-lit');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__closure(a, b, e, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int gflow_frr_cond__iface(int a, int b, int e, int c) {
  p('fixture.dart:382:5 gflow_frr_cond__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:402:7 CtxImplI.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__iface(a, b, e, c);
    return r;
  }
}

void flow_frr_cond__iface() {
  p('fixture.dart:414:6 flow_frr_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gflow_frr_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:422:5 gflow_frr_cond__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:440:8 CtxBoxI.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__field(a, b, e, c);
    this.f = r;
  }
}

void flow_frr_cond__field() {
  p('fixture.dart:452:6 flow_frr_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gflow_frr_cond__elem(int a, int b, int e, int c) {
  p('fixture.dart:461:5 gflow_frr_cond__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:476:11 ctxElemI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__elem(a, b, e, c);
  return <int>[r];
}

void flow_frr_cond__elem() {
  p('fixture.dart:487:6 flow_frr_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gctrl_1__call(int a, int b, int e, int c) {
  p('fixture.dart:495:5 gctrl_1__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:510:5 ctxCallC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__call(a, b, e, c);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:521:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:528:5 gctrl_1__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__generic() {
  p('fixture.dart:543:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:550:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__generic(a, b, e, c);
  return r;
}

int gctrl_1__file(int a, int b, int e, int c) {
  p('fixture.dart:562:5 gctrl_1__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__file() {
  p('fixture.dart:577:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:584:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:591:5 gctrl_1__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__closure() {
  p('fixture.dart:606:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:609:17 func-lit');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__closure(a, b, e, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int gctrl_1__iface(int a, int b, int e, int c) {
  p('fixture.dart:623:5 gctrl_1__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:643:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__iface(a, b, e, c);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:655:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:663:5 gctrl_1__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:681:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__field(a, b, e, c);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:693:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gctrl_1__elem(int a, int b, int e, int c) {
  p('fixture.dart:702:5 gctrl_1__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:717:11 ctxElemC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__elem(a, b, e, c);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:728:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gflow_frr_try__mixin(int a, int b, int e, int c) {
  p('fixture.dart:736:5 gflow_frr_try__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:752:7 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__mixin(a, b, e, c);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_frr_try__mixin() {
  p('fixture.dart:766:6 flow_frr_try__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int gflow_frr_cond__mixin(int a, int b, int e, int c) {
  p('fixture.dart:774:5 gflow_frr_cond__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:790:7 CtxMixinI.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__mixin(a, b, e, c);
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_frr_cond__mixin() {
  p('fixture.dart:804:6 flow_frr_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int gctrl_1__mixin(int a, int b, int e, int c) {
  p('fixture.dart:812:5 gctrl_1__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:828:7 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__mixin(a, b, e, c);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:842:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__call': flow_frr_try__call, 'flow_frr_try__generic': flow_frr_try__generic, 'flow_frr_try__file': flow_frr_try__file, 'flow_frr_try__pkg': flow_frr_try__pkg, 'flow_frr_try__closure': flow_frr_try__closure, 'flow_frr_try__iface': flow_frr_try__iface, 'flow_frr_try__field': flow_frr_try__field, 'flow_frr_try__elem': flow_frr_try__elem, 'flow_frr_cond__call': flow_frr_cond__call, 'flow_frr_cond__generic': flow_frr_cond__generic, 'flow_frr_cond__file': flow_frr_cond__file, 'flow_frr_cond__pkg': flow_frr_cond__pkg, 'flow_frr_cond__closure': flow_frr_cond__closure, 'flow_frr_cond__iface': flow_frr_cond__iface, 'flow_frr_cond__field': flow_frr_cond__field, 'flow_frr_cond__elem': flow_frr_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_frr_try__mixin': flow_frr_try__mixin, 'flow_frr_cond__mixin': flow_frr_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
