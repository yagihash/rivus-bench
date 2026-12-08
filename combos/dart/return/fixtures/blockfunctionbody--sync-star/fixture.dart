import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Iterable<int> giveflow_sync_star_yield__call(int v) sync* {
  p('fixture.dart:10:15 giveflow_sync_star_yield__call');
  yield v;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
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
  p('fixture.dart:27:6 flow_sync_star_yield__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__generic(int v) sync* {
  p('fixture.dart:34:15 giveflow_sync_star_yield__generic');
  yield v;
}

void flow_sync_star_yield__generic() {
  p('fixture.dart:39:6 flow_sync_star_yield__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:5 ctxGenE');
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

Iterable<int> giveflow_sync_star_yield__closure(int v) sync* {
  p('fixture.dart:59:15 giveflow_sync_star_yield__closure');
  yield v;
}

void flow_sync_star_yield__closure() {
  p('fixture.dart:64:6 flow_sync_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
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
  p('fixture.dart:82:15 giveflow_sync_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:92:7 CtxImplE.run');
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
  p('fixture.dart:105:6 flow_sync_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

Iterable<int> giveflow_sync_star_yield__field(int v) sync* {
  p('fixture.dart:113:15 giveflow_sync_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:121:8 CtxBoxE.run');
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
  p('fixture.dart:134:6 flow_sync_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__elem(int v) sync* {
  p('fixture.dart:143:15 giveflow_sync_star_yield__elem');
  yield v;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:148:11 ctxElemE');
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
  p('fixture.dart:160:6 flow_sync_star_yield__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Iterable<int> givectrl_1__call(int v) sync* {
  p('fixture.dart:168:15 givectrl_1__call');
  yield v;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:173:5 ctxCallC');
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
  p('fixture.dart:185:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

Iterable<int> givectrl_1__generic(int v) sync* {
  p('fixture.dart:192:15 givectrl_1__generic');
  yield v;
}

void ctrl_1__generic() {
  p('fixture.dart:197:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:204:5 ctxGenC');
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

Iterable<int> givectrl_1__closure(int v) sync* {
  p('fixture.dart:217:15 givectrl_1__closure');
  yield v;
}

void ctrl_1__closure() {
  p('fixture.dart:222:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:225:17 func-lit');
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
  p('fixture.dart:240:15 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:250:7 CtxImplC.run');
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
  p('fixture.dart:263:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

Iterable<int> givectrl_1__field(int v) sync* {
  p('fixture.dart:271:15 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:279:8 CtxBoxC.run');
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
  p('fixture.dart:292:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Iterable<int> givectrl_1__elem(int v) sync* {
  p('fixture.dart:301:15 givectrl_1__elem');
  yield v;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:306:11 ctxElemC');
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
  p('fixture.dart:318:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__call': flow_sync_star_yield__call, 'flow_sync_star_yield__generic': flow_sync_star_yield__generic, 'flow_sync_star_yield__closure': flow_sync_star_yield__closure, 'flow_sync_star_yield__iface': flow_sync_star_yield__iface, 'flow_sync_star_yield__field': flow_sync_star_yield__field, 'flow_sync_star_yield__elem': flow_sync_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
