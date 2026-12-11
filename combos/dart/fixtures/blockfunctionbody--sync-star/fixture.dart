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

Iterable<String> giveflow_sync_star_yield_string__call(String v) sync* {
  p('fixture.dart:335:18 giveflow_sync_star_yield_string__call');
  yield v;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:340:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__call(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void flow_sync_star_yield_string__call() {
  p('fixture.dart:352:6 flow_sync_star_yield_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__generic(String v) sync* {
  p('fixture.dart:358:18 giveflow_sync_star_yield_string__generic');
  yield v;
}

void flow_sync_star_yield_string__generic() {
  p('fixture.dart:363:6 flow_sync_star_yield_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:369:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__generic(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> giveflow_sync_star_yield_string__file(String v) sync* {
  p('fixture.dart:382:18 giveflow_sync_star_yield_string__file');
  yield v;
}

void flow_sync_star_yield_string__file() {
  p('fixture.dart:387:6 flow_sync_star_yield_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_sync_star_yield_string__pkg() {
  p('fixture.dart:393:6 flow_sync_star_yield_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__closure(String v) sync* {
  p('fixture.dart:399:18 giveflow_sync_star_yield_string__closure');
  yield v;
}

void flow_sync_star_yield_string__closure() {
  p('fixture.dart:404:6 flow_sync_star_yield_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:407:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = giveflow_sync_star_yield_string__closure(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  };
  ctxCl();
}

Iterable<String> giveflow_sync_star_yield_string__iface(String v) sync* {
  p('fixture.dart:421:18 giveflow_sync_star_yield_string__iface');
  yield v;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:431:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = giveflow_sync_star_yield_string__iface(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

void flow_sync_star_yield_string__iface() {
  p('fixture.dart:444:6 flow_sync_star_yield_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__field(String v) sync* {
  p('fixture.dart:451:18 giveflow_sync_star_yield_string__field');
  yield v;
}

class CtxBoxSE {
  String f = "";
}

void flow_sync_star_yield_string__field() {
  p('fixture.dart:460:6 flow_sync_star_yield_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__field(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> giveflow_sync_star_yield_string__elem(String v) sync* {
  p('fixture.dart:476:18 giveflow_sync_star_yield_string__elem');
  yield v;
}

void flow_sync_star_yield_string__elem() {
  p('fixture.dart:481:6 flow_sync_star_yield_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__elem(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__call(String v) sync* {
  p('fixture.dart:496:18 givectrl_2__call');
  yield v;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:501:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__call(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:513:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

Iterable<String> givectrl_2__generic(String v) sync* {
  p('fixture.dart:519:18 givectrl_2__generic');
  yield v;
}

void ctrl_2__generic() {
  p('fixture.dart:524:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:530:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__generic(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__file(String v) sync* {
  p('fixture.dart:543:18 givectrl_2__file');
  yield v;
}

void ctrl_2__file() {
  p('fixture.dart:548:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:554:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

Iterable<String> givectrl_2__closure(String v) sync* {
  p('fixture.dart:560:18 givectrl_2__closure');
  yield v;
}

void ctrl_2__closure() {
  p('fixture.dart:565:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:568:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = givectrl_2__closure(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  };
  ctxCl();
}

Iterable<String> givectrl_2__iface(String v) sync* {
  p('fixture.dart:582:18 givectrl_2__iface');
  yield v;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:592:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = givectrl_2__iface(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:605:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

Iterable<String> givectrl_2__field(String v) sync* {
  p('fixture.dart:612:18 givectrl_2__field');
  yield v;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:621:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__field(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__elem(String v) sync* {
  p('fixture.dart:637:18 givectrl_2__elem');
  yield v;
}

void ctrl_2__elem() {
  p('fixture.dart:642:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__elem(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<int> giveflow_sync_star_yield__mixin(int v) sync* {
  p('fixture.dart:657:15 giveflow_sync_star_yield__mixin');
  yield v;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:663:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__mixin(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_sync_star_yield__mixin() {
  p('fixture.dart:678:6 flow_sync_star_yield__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

Iterable<int> givectrl_1__mixin(int v) sync* {
  p('fixture.dart:685:15 givectrl_1__mixin');
  yield v;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:691:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__mixin(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:706:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__mixin(String v) sync* {
  p('fixture.dart:713:18 giveflow_sync_star_yield_string__mixin');
  yield v;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:719:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = giveflow_sync_star_yield_string__mixin(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_sync_star_yield_string__mixin() {
  p('fixture.dart:734:6 flow_sync_star_yield_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

Iterable<String> givectrl_2__mixin(String v) sync* {
  p('fixture.dart:741:18 givectrl_2__mixin');
  yield v;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:747:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = givectrl_2__mixin(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:762:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__call': flow_sync_star_yield__call, 'flow_sync_star_yield__generic': flow_sync_star_yield__generic, 'flow_sync_star_yield__file': flow_sync_star_yield__file, 'flow_sync_star_yield__pkg': flow_sync_star_yield__pkg, 'flow_sync_star_yield__closure': flow_sync_star_yield__closure, 'flow_sync_star_yield__iface': flow_sync_star_yield__iface, 'flow_sync_star_yield__field': flow_sync_star_yield__field, 'flow_sync_star_yield__elem': flow_sync_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_sync_star_yield_string__call': flow_sync_star_yield_string__call, 'flow_sync_star_yield_string__generic': flow_sync_star_yield_string__generic, 'flow_sync_star_yield_string__file': flow_sync_star_yield_string__file, 'flow_sync_star_yield_string__pkg': flow_sync_star_yield_string__pkg, 'flow_sync_star_yield_string__closure': flow_sync_star_yield_string__closure, 'flow_sync_star_yield_string__iface': flow_sync_star_yield_string__iface, 'flow_sync_star_yield_string__field': flow_sync_star_yield_string__field, 'flow_sync_star_yield_string__elem': flow_sync_star_yield_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_sync_star_yield__mixin': flow_sync_star_yield__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_sync_star_yield_string__mixin': flow_sync_star_yield_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
