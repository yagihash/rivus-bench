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
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void flow_default_case__call() {
  p('fixture.dart:28:6 flow_default_case__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_default_case__generic() {
  p('fixture.dart:34:6 flow_default_case__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void flow_default_case__file() {
  p('fixture.dart:56:6 flow_default_case__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_default_case__pkg() {
  p('fixture.dart:62:6 flow_default_case__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_default_case__closure() {
  p('fixture.dart:68:6 flow_default_case__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    var x = 0;
    final u = 30;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = ctxSrc;
        break;
      default:
        x = 20;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:93:8 CtxImplE.run');
    var x = 0;
    final u = 30;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = ctxSrc;
        break;
      default:
        x = 20;
    }
    sink(x);
  }
}

void flow_default_case__iface() {
  p('fixture.dart:109:6 flow_default_case__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_default_case__field() {
  p('fixture.dart:120:6 flow_default_case__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void flow_default_case__elem() {
  p('fixture.dart:139:6 flow_default_case__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:157:6 ctxCallC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:172:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:178:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:184:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:200:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:206:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:212:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:215:17 func-lit');
    var x = 0;
    final u = ctxSrc;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = 10;
        break;
      default:
        x = 20;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:237:8 CtxImplC.run');
    var x = 0;
    final u = ctxSrc;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = 10;
        break;
      default:
        x = 20;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:264:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:283:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_case__call': flow_default_case__call, 'flow_default_case__generic': flow_default_case__generic, 'flow_default_case__file': flow_default_case__file, 'flow_default_case__pkg': flow_default_case__pkg, 'flow_default_case__closure': flow_default_case__closure, 'flow_default_case__iface': flow_default_case__iface, 'flow_default_case__field': flow_default_case__field, 'flow_default_case__elem': flow_default_case__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
