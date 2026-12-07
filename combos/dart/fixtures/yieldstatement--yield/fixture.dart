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

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value__call': flow_yield_value__call, 'flow_yield_value__generic': flow_yield_value__generic, 'flow_yield_value__file': flow_yield_value__file, 'flow_yield_value__pkg': flow_yield_value__pkg, 'flow_yield_value__closure': flow_yield_value__closure, 'flow_yield_value__iface': flow_yield_value__iface, 'flow_yield_value__field': flow_yield_value__field, 'flow_yield_value__elem': flow_yield_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
