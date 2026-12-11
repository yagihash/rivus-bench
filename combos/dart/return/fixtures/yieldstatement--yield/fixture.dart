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
  return r;
}

void flow_yield_value__call() {
  p('fixture.dart:29:6 flow_yield_value__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_yield_value__generic() {
  p('fixture.dart:36:6 flow_yield_value__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:5 ctxGenE');
  final int ctxSrc = ctxP;
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:46:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void flow_yield_value__file() {
  p('fixture.dart:60:6 flow_yield_value__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_yield_value__pkg() {
  p('fixture.dart:67:6 flow_yield_value__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_yield_value__closure() {
  p('fixture.dart:74:6 flow_yield_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:79:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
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
    p('fixture.dart:101:7 CtxImplE.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:103:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

void flow_yield_value__iface() {
  p('fixture.dart:118:6 flow_yield_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:129:8 CtxBoxE.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:131:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    this.f = r;
  }
}

void flow_yield_value__field() {
  p('fixture.dart:146:6 flow_yield_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:157:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return <int>[r];
}

void flow_yield_value__elem() {
  p('fixture.dart:171:6 flow_yield_value__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:179:5 ctxCallC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:181:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:195:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:202:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:209:5 ctxGenC');
  final int ctxSrc = ctxP;
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:212:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:226:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:233:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:240:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:243:17 func-lit');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:245:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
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
    p('fixture.dart:267:7 CtxImplC.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:269:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:284:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:295:8 CtxBoxC.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:297:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:312:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:321:11 ctxElemC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:323:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:337:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:346:7 CtxMixinE.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:348:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_yield_value__mixin() {
  p('fixture.dart:365:6 flow_yield_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:374:7 CtxMixinC.run');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:376:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:393:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value__call': flow_yield_value__call, 'flow_yield_value__generic': flow_yield_value__generic, 'flow_yield_value__file': flow_yield_value__file, 'flow_yield_value__pkg': flow_yield_value__pkg, 'flow_yield_value__closure': flow_yield_value__closure, 'flow_yield_value__iface': flow_yield_value__iface, 'flow_yield_value__field': flow_yield_value__field, 'flow_yield_value__elem': flow_yield_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_yield_value__mixin': flow_yield_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
