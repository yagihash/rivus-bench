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
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:15:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:19:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void flow_yield_star_value__call() {
  p('fixture.dart:33:6 flow_yield_star_value__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_yield_star_value__generic() {
  p('fixture.dart:39:6 flow_yield_star_value__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenE');
  final int ctxSrc = ctxP;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:48:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:52:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void flow_yield_star_value__file() {
  p('fixture.dart:66:6 flow_yield_star_value__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_yield_star_value__pkg() {
  p('fixture.dart:72:6 flow_yield_star_value__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_yield_star_value__closure() {
  p('fixture.dart:78:6 flow_yield_star_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:83:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:87:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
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
    p('fixture.dart:108:8 CtxImplE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:110:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:114:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

void flow_yield_star_value__iface() {
  p('fixture.dart:129:6 flow_yield_star_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_yield_star_value__field() {
  p('fixture.dart:140:6 flow_yield_star_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:146:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:150:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void flow_yield_star_value__elem() {
  p('fixture.dart:164:6 flow_yield_star_value__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:169:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:173:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:187:6 ctxCallC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:189:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:193:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:207:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:213:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:219:6 ctxGenC');
  final int ctxSrc = ctxP;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:222:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:226:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:240:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:246:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:252:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:255:17 func-lit');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:257:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:261:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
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
    p('fixture.dart:282:8 CtxImplC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:284:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:288:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:314:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:320:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:324:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:338:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:343:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:347:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:361:6 ctxCallSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:363:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:367:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void flow_yield_star_value_string__call() {
  p('fixture.dart:381:6 flow_yield_star_value_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_yield_star_value_string__generic() {
  p('fixture.dart:387:6 flow_yield_star_value_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:393:6 ctxGenSE');
  final String ctxSrc = ctxP;
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:396:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:400:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void flow_yield_star_value_string__file() {
  p('fixture.dart:414:6 flow_yield_star_value_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_yield_star_value_string__pkg() {
  p('fixture.dart:420:6 flow_yield_star_value_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_yield_star_value_string__closure() {
  p('fixture.dart:426:6 flow_yield_star_value_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:429:17 func-lit');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:431:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:435:22 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = outer(a);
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
    p('fixture.dart:456:8 CtxImplSE.run');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:458:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:462:22 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

void flow_yield_star_value_string__iface() {
  p('fixture.dart:477:6 flow_yield_star_value_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_yield_star_value_string__field() {
  p('fixture.dart:488:6 flow_yield_star_value_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:494:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:498:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void flow_yield_star_value_string__elem() {
  p('fixture.dart:512:6 flow_yield_star_value_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:517:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:521:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:535:6 ctxCallSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:537:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:541:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:555:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:561:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:567:6 ctxGenSC');
  final String ctxSrc = ctxP;
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:570:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:574:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:588:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:594:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:600:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:603:17 func-lit');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:605:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:609:22 outer');
      yield* inner(v);
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = outer(a);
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
    p('fixture.dart:630:8 CtxImplSC.run');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:632:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:636:22 outer');
      yield* inner(v);
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:651:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:662:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:668:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:672:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:686:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:691:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:695:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:710:8 CtxMixinE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:712:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:716:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_yield_star_value__mixin() {
  p('fixture.dart:733:6 flow_yield_star_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:741:8 CtxMixinC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:743:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:747:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:764:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:772:8 CtxMixinSE.run');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:774:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:778:22 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_yield_star_value_string__mixin() {
  p('fixture.dart:795:6 flow_yield_star_value_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:803:8 CtxMixinSC.run');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:805:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:809:22 outer');
      yield* inner(v);
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:826:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__call': flow_yield_star_value__call, 'flow_yield_star_value__generic': flow_yield_star_value__generic, 'flow_yield_star_value__file': flow_yield_star_value__file, 'flow_yield_star_value__pkg': flow_yield_star_value__pkg, 'flow_yield_star_value__closure': flow_yield_star_value__closure, 'flow_yield_star_value__iface': flow_yield_star_value__iface, 'flow_yield_star_value__field': flow_yield_star_value__field, 'flow_yield_star_value__elem': flow_yield_star_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_yield_star_value_string__call': flow_yield_star_value_string__call, 'flow_yield_star_value_string__generic': flow_yield_star_value_string__generic, 'flow_yield_star_value_string__file': flow_yield_star_value_string__file, 'flow_yield_star_value_string__pkg': flow_yield_star_value_string__pkg, 'flow_yield_star_value_string__closure': flow_yield_star_value_string__closure, 'flow_yield_star_value_string__iface': flow_yield_star_value_string__iface, 'flow_yield_star_value_string__field': flow_yield_star_value_string__field, 'flow_yield_star_value_string__elem': flow_yield_star_value_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_yield_star_value__mixin': flow_yield_star_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_yield_star_value_string__mixin': flow_yield_star_value_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
