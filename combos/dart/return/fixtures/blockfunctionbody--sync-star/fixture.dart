import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Iterable<int> giveflow_sync_star_yield__call(int v) sync* {
  p('fixture.dart:13:15 giveflow_sync_star_yield__call');
  yield v;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__call(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void flow_sync_star_yield__call() {
  p('fixture.dart:30:6 flow_sync_star_yield__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__generic(int v) sync* {
  p('fixture.dart:37:15 giveflow_sync_star_yield__generic');
  yield v;
}

void flow_sync_star_yield__generic() {
  p('fixture.dart:42:6 flow_sync_star_yield__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__generic(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Iterable<int> giveflow_sync_star_yield__file(int v) sync* {
  p('fixture.dart:62:15 giveflow_sync_star_yield__file');
  yield v;
}

void flow_sync_star_yield__file() {
  p('fixture.dart:67:6 flow_sync_star_yield__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_sync_star_yield__pkg() {
  p('fixture.dart:74:6 flow_sync_star_yield__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__closure(int v) sync* {
  p('fixture.dart:81:15 giveflow_sync_star_yield__closure');
  yield v;
}

void flow_sync_star_yield__closure() {
  p('fixture.dart:86:6 flow_sync_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:89:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__closure(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__iface(int v) sync* {
  p('fixture.dart:104:15 giveflow_sync_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:114:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__iface(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

void flow_sync_star_yield__iface() {
  p('fixture.dart:127:6 flow_sync_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

Iterable<int> giveflow_sync_star_yield__field(int v) sync* {
  p('fixture.dart:135:15 giveflow_sync_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:143:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__field(a);
    for (final x in ctxIt) {
      r = x;
    }
    this.f = r;
  }
}

void flow_sync_star_yield__field() {
  p('fixture.dart:156:6 flow_sync_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__elem(int v) sync* {
  p('fixture.dart:165:15 giveflow_sync_star_yield__elem');
  yield v;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:170:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__elem(a);
  for (final x in ctxIt) {
    r = x;
  }
  return <int>[r];
}

void flow_sync_star_yield__elem() {
  p('fixture.dart:182:6 flow_sync_star_yield__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Iterable<int> givectrl_1__call(int v) sync* {
  p('fixture.dart:190:15 givectrl_1__call');
  yield v;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:195:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__call(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:207:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

Iterable<int> givectrl_1__generic(int v) sync* {
  p('fixture.dart:214:15 givectrl_1__generic');
  yield v;
}

void ctrl_1__generic() {
  p('fixture.dart:219:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:226:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__generic(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Iterable<int> givectrl_1__file(int v) sync* {
  p('fixture.dart:239:15 givectrl_1__file');
  yield v;
}

void ctrl_1__file() {
  p('fixture.dart:244:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:251:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

Iterable<int> givectrl_1__closure(int v) sync* {
  p('fixture.dart:258:15 givectrl_1__closure');
  yield v;
}

void ctrl_1__closure() {
  p('fixture.dart:263:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:266:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__closure(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

Iterable<int> givectrl_1__iface(int v) sync* {
  p('fixture.dart:281:15 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:291:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__iface(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:304:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

Iterable<int> givectrl_1__field(int v) sync* {
  p('fixture.dart:312:15 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:320:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__field(a);
    for (final x in ctxIt) {
      r = x;
    }
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:333:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Iterable<int> givectrl_1__elem(int v) sync* {
  p('fixture.dart:342:15 givectrl_1__elem');
  yield v;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:347:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__elem(a);
  for (final x in ctxIt) {
    r = x;
  }
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:359:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__mixin(int v) sync* {
  p('fixture.dart:367:15 giveflow_sync_star_yield__mixin');
  yield v;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:373:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__mixin(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_sync_star_yield__mixin() {
  p('fixture.dart:388:6 flow_sync_star_yield__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

Iterable<int> givectrl_1__mixin(int v) sync* {
  p('fixture.dart:396:15 givectrl_1__mixin');
  yield v;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:402:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__mixin(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:417:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__call': flow_sync_star_yield__call, 'flow_sync_star_yield__generic': flow_sync_star_yield__generic, 'flow_sync_star_yield__file': flow_sync_star_yield__file, 'flow_sync_star_yield__pkg': flow_sync_star_yield__pkg, 'flow_sync_star_yield__closure': flow_sync_star_yield__closure, 'flow_sync_star_yield__iface': flow_sync_star_yield__iface, 'flow_sync_star_yield__field': flow_sync_star_yield__field, 'flow_sync_star_yield__elem': flow_sync_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_sync_star_yield__mixin': flow_sync_star_yield__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
