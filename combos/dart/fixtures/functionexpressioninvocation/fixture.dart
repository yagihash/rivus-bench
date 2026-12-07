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
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:18:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:22:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_invoke_arg__call() {
  p('fixture.dart:31:6 flow_invoke_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_invoke_arg__generic() {
  p('fixture.dart:37:6 flow_invoke_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:49:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:53:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_invoke_arg__file() {
  p('fixture.dart:62:6 flow_invoke_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_invoke_arg__pkg() {
  p('fixture.dart:68:6 flow_invoke_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_invoke_arg__closure() {
  p('fixture.dart:74:6 flow_invoke_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:82:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:86:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:102:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:107:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:111:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

void flow_invoke_arg__iface() {
  p('fixture.dart:121:6 flow_invoke_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_invoke_arg__field() {
  p('fixture.dart:132:6 flow_invoke_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:141:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:145:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_invoke_arg__elem() {
  p('fixture.dart:154:6 flow_invoke_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:162:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:166:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:175:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:180:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:184:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_callee_choice__call() {
  p('fixture.dart:193:6 flow_callee_choice__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_callee_choice__generic() {
  p('fixture.dart:199:6 flow_callee_choice__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:205:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:211:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:215:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_callee_choice__file() {
  p('fixture.dart:224:6 flow_callee_choice__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_callee_choice__pkg() {
  p('fixture.dart:230:6 flow_callee_choice__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_callee_choice__closure() {
  p('fixture.dart:236:6 flow_callee_choice__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:239:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:244:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:248:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:264:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:269:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:273:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

void flow_callee_choice__iface() {
  p('fixture.dart:283:6 flow_callee_choice__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_callee_choice__field() {
  p('fixture.dart:294:6 flow_callee_choice__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:303:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:307:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_callee_choice__elem() {
  p('fixture.dart:316:6 flow_callee_choice__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:324:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:328:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:337:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:342:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:346:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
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
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:373:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:377:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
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
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:406:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:410:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:426:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:431:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:435:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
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
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:465:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:469:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:478:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:486:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:490:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__call': flow_invoke_arg__call, 'flow_invoke_arg__generic': flow_invoke_arg__generic, 'flow_invoke_arg__file': flow_invoke_arg__file, 'flow_invoke_arg__pkg': flow_invoke_arg__pkg, 'flow_invoke_arg__closure': flow_invoke_arg__closure, 'flow_invoke_arg__iface': flow_invoke_arg__iface, 'flow_invoke_arg__field': flow_invoke_arg__field, 'flow_invoke_arg__elem': flow_invoke_arg__elem, 'flow_callee_choice__call': flow_callee_choice__call, 'flow_callee_choice__generic': flow_callee_choice__generic, 'flow_callee_choice__file': flow_callee_choice__file, 'flow_callee_choice__pkg': flow_callee_choice__pkg, 'flow_callee_choice__closure': flow_callee_choice__closure, 'flow_callee_choice__iface': flow_callee_choice__iface, 'flow_callee_choice__field': flow_callee_choice__field, 'flow_callee_choice__elem': flow_callee_choice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
