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

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__call': flow_yield_star_value__call, 'flow_yield_star_value__generic': flow_yield_star_value__generic, 'flow_yield_star_value__file': flow_yield_star_value__file, 'flow_yield_star_value__pkg': flow_yield_star_value__pkg, 'flow_yield_star_value__closure': flow_yield_star_value__closure, 'flow_yield_star_value__iface': flow_yield_star_value__iface, 'flow_yield_star_value__field': flow_yield_star_value__field, 'flow_yield_star_value__elem': flow_yield_star_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
