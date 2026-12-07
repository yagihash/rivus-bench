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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void flow_when_then__call() {
  p('fixture.dart:27:6 flow_when_then__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_when_then__generic() {
  p('fixture.dart:33:6 flow_when_then__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:6 ctxGenE');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void flow_when_then__file() {
  p('fixture.dart:54:6 flow_when_then__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_when_then__pkg() {
  p('fixture.dart:60:6 flow_when_then__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_when_then__closure() {
  p('fixture.dart:66:6 flow_when_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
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
    p('fixture.dart:90:8 CtxImplE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    sink(r);
  }
}

void flow_when_then__iface() {
  p('fixture.dart:105:6 flow_when_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_when_then__field() {
  p('fixture.dart:116:6 flow_when_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void flow_when_then__elem() {
  p('fixture.dart:134:6 flow_when_then__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:151:6 ctxCallI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_guard__call() {
  p('fixture.dart:165:6 flow_when_guard__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_when_guard__generic() {
  p('fixture.dart:171:6 flow_when_guard__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:177:6 ctxGenI');
  final int ctxSrc = ctxP;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_guard__file() {
  p('fixture.dart:192:6 flow_when_guard__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_when_guard__pkg() {
  p('fixture.dart:198:6 flow_when_guard__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_when_guard__closure() {
  p('fixture.dart:204:6 flow_when_guard__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:207:17 func-lit');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:228:8 CtxImplI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
  }
}

void flow_when_guard__iface() {
  p('fixture.dart:243:6 flow_when_guard__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_when_guard__field() {
  p('fixture.dart:254:6 flow_when_guard__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_guard__elem() {
  p('fixture.dart:272:6 flow_when_guard__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:289:6 ctxCallC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:303:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:309:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:315:6 ctxGenC');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:330:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:336:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:342:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:345:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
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
    p('fixture.dart:366:8 CtxImplC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:381:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:392:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:410:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_when_then__call': flow_when_then__call, 'flow_when_then__generic': flow_when_then__generic, 'flow_when_then__file': flow_when_then__file, 'flow_when_then__pkg': flow_when_then__pkg, 'flow_when_then__closure': flow_when_then__closure, 'flow_when_then__iface': flow_when_then__iface, 'flow_when_then__field': flow_when_then__field, 'flow_when_then__elem': flow_when_then__elem, 'flow_when_guard__call': flow_when_guard__call, 'flow_when_guard__generic': flow_when_guard__generic, 'flow_when_guard__file': flow_when_guard__file, 'flow_when_guard__pkg': flow_when_guard__pkg, 'flow_when_guard__closure': flow_when_guard__closure, 'flow_when_guard__iface': flow_when_guard__iface, 'flow_when_guard__field': flow_when_guard__field, 'flow_when_guard__elem': flow_when_guard__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
