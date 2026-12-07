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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__call(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void flow_sync_star_yield__call() {
  p('fixture.dart:30:6 flow_sync_star_yield__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

Iterable<int> giveflow_sync_star_yield__generic(int v) sync* {
  p('fixture.dart:36:15 giveflow_sync_star_yield__generic');
  yield v;
}

void flow_sync_star_yield__generic() {
  p('fixture.dart:41:6 flow_sync_star_yield__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__generic(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<int> giveflow_sync_star_yield__file(int v) sync* {
  p('fixture.dart:60:15 giveflow_sync_star_yield__file');
  yield v;
}

void flow_sync_star_yield__file() {
  p('fixture.dart:65:6 flow_sync_star_yield__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_sync_star_yield__pkg() {
  p('fixture.dart:71:6 flow_sync_star_yield__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

Iterable<int> giveflow_sync_star_yield__closure(int v) sync* {
  p('fixture.dart:77:15 giveflow_sync_star_yield__closure');
  yield v;
}

void flow_sync_star_yield__closure() {
  p('fixture.dart:82:6 flow_sync_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:85:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__closure(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  };
  ctxCl();
}

Iterable<int> giveflow_sync_star_yield__iface(int v) sync* {
  p('fixture.dart:99:15 giveflow_sync_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__iface(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

void flow_sync_star_yield__iface() {
  p('fixture.dart:122:6 flow_sync_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

Iterable<int> giveflow_sync_star_yield__field(int v) sync* {
  p('fixture.dart:129:15 giveflow_sync_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;
}

void flow_sync_star_yield__field() {
  p('fixture.dart:138:6 flow_sync_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__field(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<int> giveflow_sync_star_yield__elem(int v) sync* {
  p('fixture.dart:154:15 giveflow_sync_star_yield__elem');
  yield v;
}

void flow_sync_star_yield__elem() {
  p('fixture.dart:159:6 flow_sync_star_yield__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__elem(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__call(int v) sync* {
  p('fixture.dart:174:15 givectrl_1__call');
  yield v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:179:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__call(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:191:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

Iterable<int> givectrl_1__generic(int v) sync* {
  p('fixture.dart:197:15 givectrl_1__generic');
  yield v;
}

void ctrl_1__generic() {
  p('fixture.dart:202:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:208:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__generic(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__file(int v) sync* {
  p('fixture.dart:221:15 givectrl_1__file');
  yield v;
}

void ctrl_1__file() {
  p('fixture.dart:226:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:232:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

Iterable<int> givectrl_1__closure(int v) sync* {
  p('fixture.dart:238:15 givectrl_1__closure');
  yield v;
}

void ctrl_1__closure() {
  p('fixture.dart:243:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:246:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__closure(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  };
  ctxCl();
}

Iterable<int> givectrl_1__iface(int v) sync* {
  p('fixture.dart:260:15 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:270:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__iface(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:283:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

Iterable<int> givectrl_1__field(int v) sync* {
  p('fixture.dart:290:15 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:299:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__field(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__elem(int v) sync* {
  p('fixture.dart:315:15 givectrl_1__elem');
  yield v;
}

void ctrl_1__elem() {
  p('fixture.dart:320:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__elem(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__call': flow_sync_star_yield__call, 'flow_sync_star_yield__generic': flow_sync_star_yield__generic, 'flow_sync_star_yield__file': flow_sync_star_yield__file, 'flow_sync_star_yield__pkg': flow_sync_star_yield__pkg, 'flow_sync_star_yield__closure': flow_sync_star_yield__closure, 'flow_sync_star_yield__iface': flow_sync_star_yield__iface, 'flow_sync_star_yield__field': flow_sync_star_yield__field, 'flow_sync_star_yield__elem': flow_sync_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
