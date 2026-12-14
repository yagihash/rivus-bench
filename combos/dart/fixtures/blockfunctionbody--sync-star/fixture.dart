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

Iterable<String> giveflow_sync_star_yield_string__call(String v) sync* {
  p('fixture.dart:323:18 giveflow_sync_star_yield_string__call');
  yield v;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:328:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string__call(a)) {
    r = x;
  }
  sinkString(r);
}

void flow_sync_star_yield_string__call() {
  p('fixture.dart:339:6 flow_sync_star_yield_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__generic(String v) sync* {
  p('fixture.dart:345:18 giveflow_sync_star_yield_string__generic');
  yield v;
}

void flow_sync_star_yield_string__generic() {
  p('fixture.dart:350:6 flow_sync_star_yield_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:356:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string__generic(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> giveflow_sync_star_yield_string__file(String v) sync* {
  p('fixture.dart:368:18 giveflow_sync_star_yield_string__file');
  yield v;
}

void flow_sync_star_yield_string__file() {
  p('fixture.dart:373:6 flow_sync_star_yield_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_sync_star_yield_string__pkg() {
  p('fixture.dart:379:6 flow_sync_star_yield_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__closure(String v) sync* {
  p('fixture.dart:385:18 giveflow_sync_star_yield_string__closure');
  yield v;
}

void flow_sync_star_yield_string__closure() {
  p('fixture.dart:390:6 flow_sync_star_yield_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:393:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in giveflow_sync_star_yield_string__closure(a)) {
      r = x;
    }
    sinkString(r);
  };
  ctxCl();
}

Iterable<String> giveflow_sync_star_yield_string__iface(String v) sync* {
  p('fixture.dart:406:18 giveflow_sync_star_yield_string__iface');
  yield v;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:416:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in giveflow_sync_star_yield_string__iface(a)) {
      r = x;
    }
    sinkString(r);
  }
}

void flow_sync_star_yield_string__iface() {
  p('fixture.dart:428:6 flow_sync_star_yield_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__field(String v) sync* {
  p('fixture.dart:435:18 giveflow_sync_star_yield_string__field');
  yield v;
}

class CtxBoxSE {
  String f = "";
}

void flow_sync_star_yield_string__field() {
  p('fixture.dart:444:6 flow_sync_star_yield_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string__field(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> giveflow_sync_star_yield_string__elem(String v) sync* {
  p('fixture.dart:459:18 giveflow_sync_star_yield_string__elem');
  yield v;
}

void flow_sync_star_yield_string__elem() {
  p('fixture.dart:464:6 flow_sync_star_yield_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string__elem(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__call(String v) sync* {
  p('fixture.dart:478:18 givectrl_2__call');
  yield v;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:483:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in givectrl_2__call(a)) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:494:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

Iterable<String> givectrl_2__generic(String v) sync* {
  p('fixture.dart:500:18 givectrl_2__generic');
  yield v;
}

void ctrl_2__generic() {
  p('fixture.dart:505:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:511:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in givectrl_2__generic(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__file(String v) sync* {
  p('fixture.dart:523:18 givectrl_2__file');
  yield v;
}

void ctrl_2__file() {
  p('fixture.dart:528:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:534:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

Iterable<String> givectrl_2__closure(String v) sync* {
  p('fixture.dart:540:18 givectrl_2__closure');
  yield v;
}

void ctrl_2__closure() {
  p('fixture.dart:545:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:548:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in givectrl_2__closure(a)) {
      r = x;
    }
    sinkString(r);
  };
  ctxCl();
}

Iterable<String> givectrl_2__iface(String v) sync* {
  p('fixture.dart:561:18 givectrl_2__iface');
  yield v;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:571:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in givectrl_2__iface(a)) {
      r = x;
    }
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:583:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

Iterable<String> givectrl_2__field(String v) sync* {
  p('fixture.dart:590:18 givectrl_2__field');
  yield v;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:599:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in givectrl_2__field(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__elem(String v) sync* {
  p('fixture.dart:614:18 givectrl_2__elem');
  yield v;
}

void ctrl_2__elem() {
  p('fixture.dart:619:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in givectrl_2__elem(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<int> giveflow_sync_star_yield__mixin(int v) sync* {
  p('fixture.dart:633:15 giveflow_sync_star_yield__mixin');
  yield v;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:639:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in giveflow_sync_star_yield__mixin(a)) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_sync_star_yield__mixin() {
  p('fixture.dart:653:6 flow_sync_star_yield__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

Iterable<int> givectrl_1__mixin(int v) sync* {
  p('fixture.dart:660:15 givectrl_1__mixin');
  yield v;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:666:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in givectrl_1__mixin(a)) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:680:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__mixin(String v) sync* {
  p('fixture.dart:687:18 giveflow_sync_star_yield_string__mixin');
  yield v;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:693:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in giveflow_sync_star_yield_string__mixin(a)) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_sync_star_yield_string__mixin() {
  p('fixture.dart:707:6 flow_sync_star_yield_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

Iterable<String> givectrl_2__mixin(String v) sync* {
  p('fixture.dart:714:18 givectrl_2__mixin');
  yield v;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:720:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in givectrl_2__mixin(a)) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:734:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__call': flow_sync_star_yield__call, 'flow_sync_star_yield__generic': flow_sync_star_yield__generic, 'flow_sync_star_yield__file': flow_sync_star_yield__file, 'flow_sync_star_yield__pkg': flow_sync_star_yield__pkg, 'flow_sync_star_yield__closure': flow_sync_star_yield__closure, 'flow_sync_star_yield__iface': flow_sync_star_yield__iface, 'flow_sync_star_yield__field': flow_sync_star_yield__field, 'flow_sync_star_yield__elem': flow_sync_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_sync_star_yield_string__call': flow_sync_star_yield_string__call, 'flow_sync_star_yield_string__generic': flow_sync_star_yield_string__generic, 'flow_sync_star_yield_string__file': flow_sync_star_yield_string__file, 'flow_sync_star_yield_string__pkg': flow_sync_star_yield_string__pkg, 'flow_sync_star_yield_string__closure': flow_sync_star_yield_string__closure, 'flow_sync_star_yield_string__iface': flow_sync_star_yield_string__iface, 'flow_sync_star_yield_string__field': flow_sync_star_yield_string__field, 'flow_sync_star_yield_string__elem': flow_sync_star_yield_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_sync_star_yield__mixin': flow_sync_star_yield__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_sync_star_yield_string__mixin': flow_sync_star_yield_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
