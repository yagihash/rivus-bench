import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallE');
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
  return r;
}

void flow_yield_star_value__call() {
  p('fixture.dart:33:6 flow_yield_star_value__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_yield_star_value__generic() {
  p('fixture.dart:40:6 flow_yield_star_value__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:5 ctxGenE');
  final int ctxSrc = ctxP;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:50:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:54:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void flow_yield_star_value__file() {
  p('fixture.dart:68:6 flow_yield_star_value__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_yield_star_value__pkg() {
  p('fixture.dart:75:6 flow_yield_star_value__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_yield_star_value__closure() {
  p('fixture.dart:82:6 flow_yield_star_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:85:17 func-lit');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:87:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:91:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:113:7 CtxImplE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:115:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:119:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

void flow_yield_star_value__iface() {
  p('fixture.dart:134:6 flow_yield_star_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxBoxE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:147:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:151:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    this.f = r;
  }
}

void flow_yield_star_value__field() {
  p('fixture.dart:166:6 flow_yield_star_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:175:11 ctxElemE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:177:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:181:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return <int>[r];
}

void flow_yield_star_value__elem() {
  p('fixture.dart:195:6 flow_yield_star_value__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:203:5 ctxCallC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:205:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:209:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:223:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:230:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:237:5 ctxGenC');
  final int ctxSrc = ctxP;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:240:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:244:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:258:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:265:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:272:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:275:17 func-lit');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:277:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:281:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:303:7 CtxImplC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:305:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:309:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:324:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:335:8 CtxBoxC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:337:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:341:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:356:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:365:11 ctxElemC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:367:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:371:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:385:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:394:7 CtxMixinE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:396:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:400:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_yield_star_value__mixin() {
  p('fixture.dart:417:6 flow_yield_star_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:426:7 CtxMixinC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:428:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:432:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:449:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__call': flow_yield_star_value__call, 'flow_yield_star_value__generic': flow_yield_star_value__generic, 'flow_yield_star_value__file': flow_yield_star_value__file, 'flow_yield_star_value__pkg': flow_yield_star_value__pkg, 'flow_yield_star_value__closure': flow_yield_star_value__closure, 'flow_yield_star_value__iface': flow_yield_star_value__iface, 'flow_yield_star_value__field': flow_yield_star_value__field, 'flow_yield_star_value__elem': flow_yield_star_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_yield_star_value__mixin': flow_yield_star_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
