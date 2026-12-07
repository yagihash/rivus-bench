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
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = ctxSrc;
    n++;
  }
  sink(x);
}

void flow_forempty_body__call() {
  p('fixture.dart:29:6 flow_forempty_body__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_forempty_body__generic() {
  p('fixture.dart:35:6 flow_forempty_body__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = ctxSrc;
    n++;
  }
  sink(x);
}

void flow_forempty_body__file() {
  p('fixture.dart:58:6 flow_forempty_body__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_forempty_body__pkg() {
  p('fixture.dart:64:6 flow_forempty_body__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_forempty_body__closure() {
  p('fixture.dart:70:6 flow_forempty_body__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = ctxSrc;
      n++;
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
    p('fixture.dart:96:8 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = ctxSrc;
      n++;
    }
    sink(x);
  }
}

void flow_forempty_body__iface() {
  p('fixture.dart:113:6 flow_forempty_body__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_forempty_body__field() {
  p('fixture.dart:124:6 flow_forempty_body__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = ctxSrc;
    n++;
  }
  sink(x);
}

void flow_forempty_body__elem() {
  p('fixture.dart:144:6 flow_forempty_body__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = ctxSrc;
    n++;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:163:6 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void flow_forempty_cond__call() {
  p('fixture.dart:179:6 flow_forempty_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_forempty_cond__generic() {
  p('fixture.dart:185:6 flow_forempty_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:191:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void flow_forempty_cond__file() {
  p('fixture.dart:208:6 flow_forempty_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_forempty_cond__pkg() {
  p('fixture.dart:214:6 flow_forempty_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_forempty_cond__closure() {
  p('fixture.dart:220:6 flow_forempty_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:223:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = 20;
      n++;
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
    p('fixture.dart:246:8 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = 20;
      n++;
    }
    sink(x);
  }
}

void flow_forempty_cond__iface() {
  p('fixture.dart:263:6 flow_forempty_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_forempty_cond__field() {
  p('fixture.dart:274:6 flow_forempty_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void flow_forempty_cond__elem() {
  p('fixture.dart:294:6 flow_forempty_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:313:6 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:329:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:335:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:341:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:358:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:364:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:370:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:373:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = 20;
      n++;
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
    p('fixture.dart:396:8 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = 20;
      n++;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:413:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:424:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:444:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forempty_body__call': flow_forempty_body__call, 'flow_forempty_body__generic': flow_forempty_body__generic, 'flow_forempty_body__file': flow_forempty_body__file, 'flow_forempty_body__pkg': flow_forempty_body__pkg, 'flow_forempty_body__closure': flow_forempty_body__closure, 'flow_forempty_body__iface': flow_forempty_body__iface, 'flow_forempty_body__field': flow_forempty_body__field, 'flow_forempty_body__elem': flow_forempty_body__elem, 'flow_forempty_cond__call': flow_forempty_cond__call, 'flow_forempty_cond__generic': flow_forempty_cond__generic, 'flow_forempty_cond__file': flow_forempty_cond__file, 'flow_forempty_cond__pkg': flow_forempty_cond__pkg, 'flow_forempty_cond__closure': flow_forempty_cond__closure, 'flow_forempty_cond__iface': flow_forempty_cond__iface, 'flow_forempty_cond__field': flow_forempty_cond__field, 'flow_forempty_cond__elem': flow_forempty_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
