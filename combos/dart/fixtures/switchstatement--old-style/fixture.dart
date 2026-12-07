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
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case12__call() {
  p('fixture.dart:33:6 flow_old_case12__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_old_case12__generic() {
  p('fixture.dart:39:6 flow_old_case12__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case12__file() {
  p('fixture.dart:66:6 flow_old_case12__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_old_case12__pkg() {
  p('fixture.dart:72:6 flow_old_case12__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_old_case12__closure() {
  p('fixture.dart:78:6 flow_old_case12__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    var x = 0;
    final s = 40 & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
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
    p('fixture.dart:108:8 CtxImplE.run');
    var x = 0;
    final s = 40 & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_old_case12__iface() {
  p('fixture.dart:129:6 flow_old_case12__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_old_case12__field() {
  p('fixture.dart:140:6 flow_old_case12__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case12__elem() {
  p('fixture.dart:164:6 flow_old_case12__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:187:6 ctxCallI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_scrutinee__call() {
  p('fixture.dart:207:6 flow_old_scrutinee__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_old_scrutinee__generic() {
  p('fixture.dart:213:6 flow_old_scrutinee__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:219:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_scrutinee__file() {
  p('fixture.dart:240:6 flow_old_scrutinee__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_old_scrutinee__pkg() {
  p('fixture.dart:246:6 flow_old_scrutinee__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_old_scrutinee__closure() {
  p('fixture.dart:252:6 flow_old_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:255:17 func-lit');
    var x = 0;
    final s = ctxSrc & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:282:8 CtxImplI.run');
    var x = 0;
    final s = ctxSrc & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_old_scrutinee__iface() {
  p('fixture.dart:303:6 flow_old_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_old_scrutinee__field() {
  p('fixture.dart:314:6 flow_old_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_scrutinee__elem() {
  p('fixture.dart:338:6 flow_old_scrutinee__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:361:6 ctxCallC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:381:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:387:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:393:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:414:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:420:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:426:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:429:17 func-lit');
    var x = 0;
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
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
    p('fixture.dart:456:8 CtxImplC.run');
    var x = 0;
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:477:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:488:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:512:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_case12__call': flow_old_case12__call, 'flow_old_case12__generic': flow_old_case12__generic, 'flow_old_case12__file': flow_old_case12__file, 'flow_old_case12__pkg': flow_old_case12__pkg, 'flow_old_case12__closure': flow_old_case12__closure, 'flow_old_case12__iface': flow_old_case12__iface, 'flow_old_case12__field': flow_old_case12__field, 'flow_old_case12__elem': flow_old_case12__elem, 'flow_old_scrutinee__call': flow_old_scrutinee__call, 'flow_old_scrutinee__generic': flow_old_scrutinee__generic, 'flow_old_scrutinee__file': flow_old_scrutinee__file, 'flow_old_scrutinee__pkg': flow_old_scrutinee__pkg, 'flow_old_scrutinee__closure': flow_old_scrutinee__closure, 'flow_old_scrutinee__iface': flow_old_scrutinee__iface, 'flow_old_scrutinee__field': flow_old_scrutinee__field, 'flow_old_scrutinee__elem': flow_old_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
