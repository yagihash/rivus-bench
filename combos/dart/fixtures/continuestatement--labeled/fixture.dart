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
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_inner__call() {
  p('fixture.dart:31:6 flow_continue_inner__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_continue_inner__generic() {
  p('fixture.dart:37:6 flow_continue_inner__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_inner__file() {
  p('fixture.dart:62:6 flow_continue_inner__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_continue_inner__pkg() {
  p('fixture.dart:68:6 flow_continue_inner__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_continue_inner__closure() {
  p('fixture.dart:74:6 flow_continue_inner__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    var x = 10;
    final c = 40;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = ctxSrc;
      }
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
    p('fixture.dart:102:8 CtxImplE.run');
    var x = 10;
    final c = 40;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = ctxSrc;
      }
      x = 30;
    }
    sink(x);
  }
}

void flow_continue_inner__iface() {
  p('fixture.dart:121:6 flow_continue_inner__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_continue_inner__field() {
  p('fixture.dart:132:6 flow_continue_inner__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_inner__elem() {
  p('fixture.dart:154:6 flow_continue_inner__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:175:6 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_outer_cond__call() {
  p('fixture.dart:193:6 flow_continue_outer_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_continue_outer_cond__generic() {
  p('fixture.dart:199:6 flow_continue_outer_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:205:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_outer_cond__file() {
  p('fixture.dart:224:6 flow_continue_outer_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_continue_outer_cond__pkg() {
  p('fixture.dart:230:6 flow_continue_outer_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_continue_outer_cond__closure() {
  p('fixture.dart:236:6 flow_continue_outer_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:239:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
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
    p('fixture.dart:264:8 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    sink(x);
  }
}

void flow_continue_outer_cond__iface() {
  p('fixture.dart:283:6 flow_continue_outer_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_continue_outer_cond__field() {
  p('fixture.dart:294:6 flow_continue_outer_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_outer_cond__elem() {
  p('fixture.dart:316:6 flow_continue_outer_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:337:6 ctxCallC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:355:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:361:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:367:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:386:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:392:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:398:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:401:17 func-lit');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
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
    p('fixture.dart:426:8 CtxImplC.run');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:445:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:456:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:478:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_inner__call': flow_continue_inner__call, 'flow_continue_inner__generic': flow_continue_inner__generic, 'flow_continue_inner__file': flow_continue_inner__file, 'flow_continue_inner__pkg': flow_continue_inner__pkg, 'flow_continue_inner__closure': flow_continue_inner__closure, 'flow_continue_inner__iface': flow_continue_inner__iface, 'flow_continue_inner__field': flow_continue_inner__field, 'flow_continue_inner__elem': flow_continue_inner__elem, 'flow_continue_outer_cond__call': flow_continue_outer_cond__call, 'flow_continue_outer_cond__generic': flow_continue_outer_cond__generic, 'flow_continue_outer_cond__file': flow_continue_outer_cond__file, 'flow_continue_outer_cond__pkg': flow_continue_outer_cond__pkg, 'flow_continue_outer_cond__closure': flow_continue_outer_cond__closure, 'flow_continue_outer_cond__iface': flow_continue_outer_cond__iface, 'flow_continue_outer_cond__field': flow_continue_outer_cond__field, 'flow_continue_outer_cond__elem': flow_continue_outer_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
