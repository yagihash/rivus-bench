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
  for (final x in outer(a)) {
    r = x;
  }
  return r;
}

void flow_yield_star_value__call() {
  p('fixture.dart:32:6 flow_yield_star_value__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_yield_star_value__generic() {
  p('fixture.dart:39:6 flow_yield_star_value__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:5 ctxGenE');
  final int ctxSrc = ctxP;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:49:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:53:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  return r;
}

void flow_yield_star_value__file() {
  p('fixture.dart:66:6 flow_yield_star_value__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_yield_star_value__pkg() {
  p('fixture.dart:73:6 flow_yield_star_value__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_yield_star_value__closure() {
  p('fixture.dart:80:6 flow_yield_star_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:85:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:89:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in outer(a)) {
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
    p('fixture.dart:110:7 CtxImplE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:112:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:116:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    return r;
  }
}

void flow_yield_star_value__iface() {
  p('fixture.dart:130:6 flow_yield_star_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:141:8 CtxBoxE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:143:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:147:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    this.f = r;
  }
}

void flow_yield_star_value__field() {
  p('fixture.dart:161:6 flow_yield_star_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:170:11 ctxElemE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:172:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:176:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  return <int>[r];
}

void flow_yield_star_value__elem() {
  p('fixture.dart:189:6 flow_yield_star_value__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:197:5 ctxCallC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:199:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:203:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:216:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:223:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:230:5 ctxGenC');
  final int ctxSrc = ctxP;
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:233:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:237:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:250:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:257:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:264:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:267:17 func-lit');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:269:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:273:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in outer(a)) {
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
    p('fixture.dart:294:7 CtxImplC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:296:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:300:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:314:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:325:8 CtxBoxC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:327:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:331:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:345:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:354:11 ctxElemC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:356:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:360:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:373:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:382:7 CtxMixinE.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:384:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:388:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_yield_star_value__mixin() {
  p('fixture.dart:404:6 flow_yield_star_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:413:7 CtxMixinC.run');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:415:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:419:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:435:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__call': flow_yield_star_value__call, 'flow_yield_star_value__generic': flow_yield_star_value__generic, 'flow_yield_star_value__file': flow_yield_star_value__file, 'flow_yield_star_value__pkg': flow_yield_star_value__pkg, 'flow_yield_star_value__closure': flow_yield_star_value__closure, 'flow_yield_star_value__iface': flow_yield_star_value__iface, 'flow_yield_star_value__field': flow_yield_star_value__field, 'flow_yield_star_value__elem': flow_yield_star_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_yield_star_value__mixin': flow_yield_star_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
