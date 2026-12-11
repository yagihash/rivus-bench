import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:15:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void flow_yield_value__call() {
  p('fixture.dart:29:6 flow_yield_value__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_yield_value__generic() {
  p('fixture.dart:35:6 flow_yield_value__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:6 ctxGenE');
  final int ctxSrc = ctxP;
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:44:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void flow_yield_value__file() {
  p('fixture.dart:58:6 flow_yield_value__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_yield_value__pkg() {
  p('fixture.dart:64:6 flow_yield_value__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_yield_value__closure() {
  p('fixture.dart:70:6 flow_yield_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:75:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:96:8 CtxImplE.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:98:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

void flow_yield_value__iface() {
  p('fixture.dart:113:6 flow_yield_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_yield_value__field() {
  p('fixture.dart:124:6 flow_yield_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:130:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void flow_yield_value__elem() {
  p('fixture.dart:144:6 flow_yield_value__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:149:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:163:6 ctxCallC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:165:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:179:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:185:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:191:6 ctxGenC');
  final int ctxSrc = ctxP;
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:194:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:208:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:214:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:220:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:223:17 func-lit');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:225:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:246:8 CtxImplC.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:248:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:263:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:274:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:280:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:294:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:299:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:313:6 ctxCallSE');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:315:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void flow_yield_value_string__call() {
  p('fixture.dart:329:6 flow_yield_value_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_yield_value_string__generic() {
  p('fixture.dart:335:6 flow_yield_value_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:341:6 ctxGenSE');
  final String ctxSrc = ctxP;
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:344:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void flow_yield_value_string__file() {
  p('fixture.dart:358:6 flow_yield_value_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_yield_value_string__pkg() {
  p('fixture.dart:364:6 flow_yield_value_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_yield_value_string__closure() {
  p('fixture.dart:370:6 flow_yield_value_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:373:17 func-lit');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:375:22 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:396:8 CtxImplSE.run');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:398:22 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

void flow_yield_value_string__iface() {
  p('fixture.dart:413:6 flow_yield_value_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_yield_value_string__field() {
  p('fixture.dart:424:6 flow_yield_value_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:430:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void flow_yield_value_string__elem() {
  p('fixture.dart:444:6 flow_yield_value_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:449:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:463:6 ctxCallSC');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:465:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:479:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:485:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:491:6 ctxGenSC');
  final String ctxSrc = ctxP;
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:494:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:508:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:514:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:520:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:523:17 func-lit');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:525:22 gen');
      yield v;
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:546:8 CtxImplSC.run');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:548:22 gen');
      yield v;
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:563:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:574:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:580:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:594:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:599:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:614:8 CtxMixinE.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:616:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_yield_value__mixin() {
  p('fixture.dart:633:6 flow_yield_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:641:8 CtxMixinC.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:643:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:660:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:668:8 CtxMixinSE.run');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:670:22 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_yield_value_string__mixin() {
  p('fixture.dart:687:6 flow_yield_value_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:695:8 CtxMixinSC.run');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:697:22 gen');
      yield v;
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:714:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value__call': flow_yield_value__call, 'flow_yield_value__generic': flow_yield_value__generic, 'flow_yield_value__file': flow_yield_value__file, 'flow_yield_value__pkg': flow_yield_value__pkg, 'flow_yield_value__closure': flow_yield_value__closure, 'flow_yield_value__iface': flow_yield_value__iface, 'flow_yield_value__field': flow_yield_value__field, 'flow_yield_value__elem': flow_yield_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_yield_value_string__call': flow_yield_value_string__call, 'flow_yield_value_string__generic': flow_yield_value_string__generic, 'flow_yield_value_string__file': flow_yield_value_string__file, 'flow_yield_value_string__pkg': flow_yield_value_string__pkg, 'flow_yield_value_string__closure': flow_yield_value_string__closure, 'flow_yield_value_string__iface': flow_yield_value_string__iface, 'flow_yield_value_string__field': flow_yield_value_string__field, 'flow_yield_value_string__elem': flow_yield_value_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_yield_value__mixin': flow_yield_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_yield_value_string__mixin': flow_yield_value_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
