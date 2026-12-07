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
  for (final x in giveflow_sync_star_yield__call(a)) {
    r = x;
  }
  sink(r);
}

void flow_sync_star_yield__call() {
  p('fixture.dart:29:6 flow_sync_star_yield__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

Iterable<int> giveflow_sync_star_yield__generic(int v) sync* {
  p('fixture.dart:35:15 giveflow_sync_star_yield__generic');
  yield v;
}

void flow_sync_star_yield__generic() {
  p('fixture.dart:40:6 flow_sync_star_yield__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield__generic(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> giveflow_sync_star_yield__file(int v) sync* {
  p('fixture.dart:58:15 giveflow_sync_star_yield__file');
  yield v;
}

void flow_sync_star_yield__file() {
  p('fixture.dart:63:6 flow_sync_star_yield__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_sync_star_yield__pkg() {
  p('fixture.dart:69:6 flow_sync_star_yield__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

Iterable<int> giveflow_sync_star_yield__closure(int v) sync* {
  p('fixture.dart:75:15 giveflow_sync_star_yield__closure');
  yield v;
}

void flow_sync_star_yield__closure() {
  p('fixture.dart:80:6 flow_sync_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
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
  p('fixture.dart:96:15 giveflow_sync_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:106:8 CtxImplE.run');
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
  p('fixture.dart:118:6 flow_sync_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

Iterable<int> giveflow_sync_star_yield__field(int v) sync* {
  p('fixture.dart:125:15 giveflow_sync_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;
}

void flow_sync_star_yield__field() {
  p('fixture.dart:134:6 flow_sync_star_yield__field');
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
  p('fixture.dart:149:15 giveflow_sync_star_yield__elem');
  yield v;
}

void flow_sync_star_yield__elem() {
  p('fixture.dart:154:6 flow_sync_star_yield__elem');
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
  p('fixture.dart:168:15 givectrl_1__call');
  yield v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:173:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__call(a)) {
    r = x;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:184:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

Iterable<int> givectrl_1__generic(int v) sync* {
  p('fixture.dart:190:15 givectrl_1__generic');
  yield v;
}

void ctrl_1__generic() {
  p('fixture.dart:195:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:201:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__generic(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__file(int v) sync* {
  p('fixture.dart:213:15 givectrl_1__file');
  yield v;
}

void ctrl_1__file() {
  p('fixture.dart:218:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:224:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

Iterable<int> givectrl_1__closure(int v) sync* {
  p('fixture.dart:230:15 givectrl_1__closure');
  yield v;
}

void ctrl_1__closure() {
  p('fixture.dart:235:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:238:17 func-lit');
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
  p('fixture.dart:251:15 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:261:8 CtxImplC.run');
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
  p('fixture.dart:273:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

Iterable<int> givectrl_1__field(int v) sync* {
  p('fixture.dart:280:15 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:289:6 ctrl_1__field');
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
  p('fixture.dart:304:15 givectrl_1__elem');
  yield v;
}

void ctrl_1__elem() {
  p('fixture.dart:309:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__call': flow_sync_star_yield__call, 'flow_sync_star_yield__generic': flow_sync_star_yield__generic, 'flow_sync_star_yield__file': flow_sync_star_yield__file, 'flow_sync_star_yield__pkg': flow_sync_star_yield__pkg, 'flow_sync_star_yield__closure': flow_sync_star_yield__closure, 'flow_sync_star_yield__iface': flow_sync_star_yield__iface, 'flow_sync_star_yield__field': flow_sync_star_yield__field, 'flow_sync_star_yield__elem': flow_sync_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
