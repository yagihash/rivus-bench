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
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = ctxSrc;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_try__call() {
  p('fixture.dart:35:6 flow_finally_try__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_finally_try__generic() {
  p('fixture.dart:41:6 flow_finally_try__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = ctxSrc;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_try__file() {
  p('fixture.dart:70:6 flow_finally_try__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_finally_try__pkg() {
  p('fixture.dart:76:6 flow_finally_try__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_finally_try__closure() {
  p('fixture.dart:82:6 flow_finally_try__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:85:17 func-lit');
    var x = 10;
    final c = 40;
    final u = 50;
    try {
      try {
        if (c >= 0 && d()) {
          throw 1;
        }
        x = ctxSrc;
      } finally {
        if (d()) {
          x = 30;
        }
      }
    } catch (e) {
      // the throw ends here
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
    p('fixture.dart:114:8 CtxImplE.run');
    var x = 10;
    final c = 40;
    final u = 50;
    try {
      try {
        if (c >= 0 && d()) {
          throw 1;
        }
        x = ctxSrc;
      } finally {
        if (d()) {
          x = 30;
        }
      }
    } catch (e) {
      // the throw ends here
    }
    sink(x);
  }
}

void flow_finally_try__iface() {
  p('fixture.dart:137:6 flow_finally_try__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_finally_try__field() {
  p('fixture.dart:148:6 flow_finally_try__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = ctxSrc;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_try__elem() {
  p('fixture.dart:174:6 flow_finally_try__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = ctxSrc;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:199:6 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_cond__call() {
  p('fixture.dart:221:6 flow_finally_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_finally_cond__generic() {
  p('fixture.dart:227:6 flow_finally_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:233:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_cond__file() {
  p('fixture.dart:256:6 flow_finally_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_finally_cond__pkg() {
  p('fixture.dart:262:6 flow_finally_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_finally_cond__closure() {
  p('fixture.dart:268:6 flow_finally_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:271:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    try {
      try {
        if (c >= 0 && d()) {
          throw 1;
        }
        x = 20;
      } finally {
        if (d()) {
          x = 30;
        }
      }
    } catch (e) {
      // the throw ends here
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
    p('fixture.dart:300:8 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    try {
      try {
        if (c >= 0 && d()) {
          throw 1;
        }
        x = 20;
      } finally {
        if (d()) {
          x = 30;
        }
      }
    } catch (e) {
      // the throw ends here
    }
    sink(x);
  }
}

void flow_finally_cond__iface() {
  p('fixture.dart:323:6 flow_finally_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_finally_cond__field() {
  p('fixture.dart:334:6 flow_finally_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_cond__elem() {
  p('fixture.dart:360:6 flow_finally_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:385:6 ctxCallC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:407:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:413:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:419:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:442:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:448:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:454:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:457:17 func-lit');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    try {
      try {
        if (c >= 0 && d()) {
          throw 1;
        }
        x = 20;
      } finally {
        if (d()) {
          x = 30;
        }
      }
    } catch (e) {
      // the throw ends here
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
    p('fixture.dart:486:8 CtxImplC.run');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    try {
      try {
        if (c >= 0 && d()) {
          throw 1;
        }
        x = 20;
      } finally {
        if (d()) {
          x = 30;
        }
      }
    } catch (e) {
      // the throw ends here
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:509:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:520:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:546:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_finally_try__call': flow_finally_try__call, 'flow_finally_try__generic': flow_finally_try__generic, 'flow_finally_try__file': flow_finally_try__file, 'flow_finally_try__pkg': flow_finally_try__pkg, 'flow_finally_try__closure': flow_finally_try__closure, 'flow_finally_try__iface': flow_finally_try__iface, 'flow_finally_try__field': flow_finally_try__field, 'flow_finally_try__elem': flow_finally_try__elem, 'flow_finally_cond__call': flow_finally_cond__call, 'flow_finally_cond__generic': flow_finally_cond__generic, 'flow_finally_cond__file': flow_finally_cond__file, 'flow_finally_cond__pkg': flow_finally_cond__pkg, 'flow_finally_cond__closure': flow_finally_cond__closure, 'flow_finally_cond__iface': flow_finally_cond__iface, 'flow_finally_cond__field': flow_finally_cond__field, 'flow_finally_cond__elem': flow_finally_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
