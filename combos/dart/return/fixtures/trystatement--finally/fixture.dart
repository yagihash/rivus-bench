import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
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
  return x;
}

void flow_finally_try__call() {
  p('fixture.dart:32:6 flow_finally_try__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_finally_try__generic() {
  p('fixture.dart:39:6 flow_finally_try__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:5 ctxGenE');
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
  return x;
}

void flow_finally_try__closure() {
  p('fixture.dart:69:6 flow_finally_try__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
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
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:102:7 CtxImplE.run');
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
    return x;
  }
}

void flow_finally_try__iface() {
  p('fixture.dart:125:6 flow_finally_try__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:136:8 CtxBoxE.run');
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
    this.f = x;
  }
}

void flow_finally_try__field() {
  p('fixture.dart:159:6 flow_finally_try__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:168:11 ctxElemE');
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
  return <int>[x];
}

void flow_finally_try__elem() {
  p('fixture.dart:190:6 flow_finally_try__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:198:5 ctxCallI');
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
  return x;
}

void flow_finally_cond__call() {
  p('fixture.dart:220:6 flow_finally_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_finally_cond__generic() {
  p('fixture.dart:227:6 flow_finally_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:234:5 ctxGenI');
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
  return x;
}

void flow_finally_cond__closure() {
  p('fixture.dart:257:6 flow_finally_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:260:17 func-lit');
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
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:290:7 CtxImplI.run');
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
    return x;
  }
}

void flow_finally_cond__iface() {
  p('fixture.dart:313:6 flow_finally_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:324:8 CtxBoxI.run');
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
    this.f = x;
  }
}

void flow_finally_cond__field() {
  p('fixture.dart:347:6 flow_finally_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:356:11 ctxElemI');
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
  return <int>[x];
}

void flow_finally_cond__elem() {
  p('fixture.dart:378:6 flow_finally_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:386:5 ctxCallC');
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
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:408:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:415:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:422:5 ctxGenC');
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
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:445:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:448:17 func-lit');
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
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:478:7 CtxImplC.run');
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
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:501:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:512:8 CtxBoxC.run');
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
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:535:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:544:11 ctxElemC');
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
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:566:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_finally_try__call': flow_finally_try__call, 'flow_finally_try__generic': flow_finally_try__generic, 'flow_finally_try__closure': flow_finally_try__closure, 'flow_finally_try__iface': flow_finally_try__iface, 'flow_finally_try__field': flow_finally_try__field, 'flow_finally_try__elem': flow_finally_try__elem, 'flow_finally_cond__call': flow_finally_cond__call, 'flow_finally_cond__generic': flow_finally_cond__generic, 'flow_finally_cond__closure': flow_finally_cond__closure, 'flow_finally_cond__iface': flow_finally_cond__iface, 'flow_finally_cond__field': flow_finally_cond__field, 'flow_finally_cond__elem': flow_finally_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
