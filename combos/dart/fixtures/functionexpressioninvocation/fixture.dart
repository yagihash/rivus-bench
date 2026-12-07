import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:15:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:19:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_invoke_arg__call() {
  p('fixture.dart:28:6 flow_invoke_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_invoke_arg__generic() {
  p('fixture.dart:34:6 flow_invoke_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:46:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:50:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_invoke_arg__closure() {
  p('fixture.dart:59:6 flow_invoke_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:62:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:67:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:71:16 func-lit');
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
    p('fixture.dart:87:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:92:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:96:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

void flow_invoke_arg__iface() {
  p('fixture.dart:106:6 flow_invoke_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_invoke_arg__field() {
  p('fixture.dart:117:6 flow_invoke_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:126:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:130:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_invoke_arg__elem() {
  p('fixture.dart:139:6 flow_invoke_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:147:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:151:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:160:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:165:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:169:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_callee_choice__call() {
  p('fixture.dart:178:6 flow_callee_choice__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_callee_choice__generic() {
  p('fixture.dart:184:6 flow_callee_choice__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:190:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:196:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:200:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_callee_choice__closure() {
  p('fixture.dart:209:6 flow_callee_choice__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:212:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:217:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:221:16 func-lit');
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
    p('fixture.dart:237:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:242:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:246:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

void flow_callee_choice__iface() {
  p('fixture.dart:256:6 flow_callee_choice__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_callee_choice__field() {
  p('fixture.dart:267:6 flow_callee_choice__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:276:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:280:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_callee_choice__elem() {
  p('fixture.dart:289:6 flow_callee_choice__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:297:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:301:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:310:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:315:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:319:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:328:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:334:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:340:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:346:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:350:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctrl_1__closure() {
  p('fixture.dart:359:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:362:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:367:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:371:16 func-lit');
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
    p('fixture.dart:387:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:392:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:396:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:406:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:417:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:426:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:430:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:439:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:447:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:451:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__call': flow_invoke_arg__call, 'flow_invoke_arg__generic': flow_invoke_arg__generic, 'flow_invoke_arg__closure': flow_invoke_arg__closure, 'flow_invoke_arg__iface': flow_invoke_arg__iface, 'flow_invoke_arg__field': flow_invoke_arg__field, 'flow_invoke_arg__elem': flow_invoke_arg__elem, 'flow_callee_choice__call': flow_callee_choice__call, 'flow_callee_choice__generic': flow_callee_choice__generic, 'flow_callee_choice__closure': flow_callee_choice__closure, 'flow_callee_choice__iface': flow_callee_choice__iface, 'flow_callee_choice__field': flow_callee_choice__field, 'flow_callee_choice__elem': flow_callee_choice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
