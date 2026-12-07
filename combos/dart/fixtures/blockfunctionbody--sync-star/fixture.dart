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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield__call(a)) {
    r = x;
  }
  sink(r);
}

void flow_sync_star_yield__call() {
  p('fixture.dart:26:6 flow_sync_star_yield__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

Iterable<int> giveflow_sync_star_yield__generic(int v) sync* {
  p('fixture.dart:32:15 giveflow_sync_star_yield__generic');
  yield v;
}

void flow_sync_star_yield__generic() {
  p('fixture.dart:37:6 flow_sync_star_yield__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield__generic(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> giveflow_sync_star_yield__closure(int v) sync* {
  p('fixture.dart:55:15 giveflow_sync_star_yield__closure');
  yield v;
}

void flow_sync_star_yield__closure() {
  p('fixture.dart:60:6 flow_sync_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in giveflow_sync_star_yield__closure(a)) {
      r = x;
    }
    sink(r);
  };
  ctxCl();
}

Iterable<int> giveflow_sync_star_yield__iface(int v) sync* {
  p('fixture.dart:76:15 giveflow_sync_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:86:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in giveflow_sync_star_yield__iface(a)) {
      r = x;
    }
    sink(r);
  }
}

void flow_sync_star_yield__iface() {
  p('fixture.dart:98:6 flow_sync_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

Iterable<int> giveflow_sync_star_yield__field(int v) sync* {
  p('fixture.dart:105:15 giveflow_sync_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;
}

void flow_sync_star_yield__field() {
  p('fixture.dart:114:6 flow_sync_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield__field(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> giveflow_sync_star_yield__elem(int v) sync* {
  p('fixture.dart:129:15 giveflow_sync_star_yield__elem');
  yield v;
}

void flow_sync_star_yield__elem() {
  p('fixture.dart:134:6 flow_sync_star_yield__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield__elem(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__call(int v) sync* {
  p('fixture.dart:148:15 givectrl_1__call');
  yield v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:153:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__call(a)) {
    r = x;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

Iterable<int> givectrl_1__generic(int v) sync* {
  p('fixture.dart:170:15 givectrl_1__generic');
  yield v;
}

void ctrl_1__generic() {
  p('fixture.dart:175:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:181:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__generic(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__closure(int v) sync* {
  p('fixture.dart:193:15 givectrl_1__closure');
  yield v;
}

void ctrl_1__closure() {
  p('fixture.dart:198:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:201:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in givectrl_1__closure(a)) {
      r = x;
    }
    sink(r);
  };
  ctxCl();
}

Iterable<int> givectrl_1__iface(int v) sync* {
  p('fixture.dart:214:15 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:224:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in givectrl_1__iface(a)) {
      r = x;
    }
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:236:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

Iterable<int> givectrl_1__field(int v) sync* {
  p('fixture.dart:243:15 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:252:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__field(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__elem(int v) sync* {
  p('fixture.dart:267:15 givectrl_1__elem');
  yield v;
}

void ctrl_1__elem() {
  p('fixture.dart:272:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__elem(a)) {
    r = x;
  }
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__call': flow_sync_star_yield__call, 'flow_sync_star_yield__generic': flow_sync_star_yield__generic, 'flow_sync_star_yield__closure': flow_sync_star_yield__closure, 'flow_sync_star_yield__iface': flow_sync_star_yield__iface, 'flow_sync_star_yield__field': flow_sync_star_yield__field, 'flow_sync_star_yield__elem': flow_sync_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
