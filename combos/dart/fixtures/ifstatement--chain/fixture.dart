import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_then__call() {
  p('fixture.dart:26:6 flow_chain_then__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_chain_then__generic() {
  p('fixture.dart:32:6 flow_chain_then__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:6 ctxGenE');
  final int ctxSrc = ctxP;
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_then__closure() {
  p('fixture.dart:55:6 flow_chain_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:58:17 func-lit');
    int x;
    final c = 40;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = ctxSrc;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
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
    p('fixture.dart:81:8 CtxImplE.run');
    int x;
    final c = 40;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = ctxSrc;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    sink(x);
  }
}

void flow_chain_then__iface() {
  p('fixture.dart:98:6 flow_chain_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_chain_then__field() {
  p('fixture.dart:109:6 flow_chain_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_then__elem() {
  p('fixture.dart:129:6 flow_chain_then__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:148:6 ctxCallI');
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_cond__call() {
  p('fixture.dart:164:6 flow_chain_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_chain_cond__generic() {
  p('fixture.dart:170:6 flow_chain_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:176:6 ctxGenI');
  final int ctxSrc = ctxP;
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_cond__closure() {
  p('fixture.dart:193:6 flow_chain_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:196:17 func-lit');
    int x;
    final c = ctxSrc;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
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
    p('fixture.dart:219:8 CtxImplI.run');
    int x;
    final c = ctxSrc;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    sink(x);
  }
}

void flow_chain_cond__iface() {
  p('fixture.dart:236:6 flow_chain_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_chain_cond__field() {
  p('fixture.dart:247:6 flow_chain_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_cond__elem() {
  p('fixture.dart:267:6 flow_chain_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:286:6 ctxCallC');
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:302:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:308:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:314:6 ctxGenC');
  final int ctxSrc = ctxP;
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void ctrl_1__closure() {
  p('fixture.dart:331:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:334:17 func-lit');
    int x;
    final c = 40;
    final c2 = 50;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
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
    p('fixture.dart:357:8 CtxImplC.run');
    int x;
    final c = 40;
    final c2 = 50;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:374:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:385:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:405:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_chain_then__call': flow_chain_then__call, 'flow_chain_then__generic': flow_chain_then__generic, 'flow_chain_then__closure': flow_chain_then__closure, 'flow_chain_then__iface': flow_chain_then__iface, 'flow_chain_then__field': flow_chain_then__field, 'flow_chain_then__elem': flow_chain_then__elem, 'flow_chain_cond__call': flow_chain_cond__call, 'flow_chain_cond__generic': flow_chain_cond__generic, 'flow_chain_cond__closure': flow_chain_cond__closure, 'flow_chain_cond__iface': flow_chain_cond__iface, 'flow_chain_cond__field': flow_chain_cond__field, 'flow_chain_cond__elem': flow_chain_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
