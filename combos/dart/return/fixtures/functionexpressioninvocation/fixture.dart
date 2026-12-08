import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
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
  return r;
}

void flow_invoke_arg__call() {
  p('fixture.dart:28:6 flow_invoke_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_invoke_arg__generic() {
  p('fixture.dart:35:6 flow_invoke_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:42:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:48:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:52:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void flow_invoke_arg__closure() {
  p('fixture.dart:61:6 flow_invoke_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:64:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:69:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:73:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:90:7 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:95:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:99:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

void flow_invoke_arg__iface() {
  p('fixture.dart:109:6 flow_invoke_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:120:8 CtxBoxE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:125:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:129:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    this.f = r;
  }
}

void flow_invoke_arg__field() {
  p('fixture.dart:139:6 flow_invoke_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:148:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:153:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:157:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return <int>[r];
}

void flow_invoke_arg__elem() {
  p('fixture.dart:166:6 flow_invoke_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:174:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:179:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:183:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void flow_callee_choice__call() {
  p('fixture.dart:192:6 flow_callee_choice__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_callee_choice__generic() {
  p('fixture.dart:199:6 flow_callee_choice__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:206:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:212:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:216:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void flow_callee_choice__closure() {
  p('fixture.dart:225:6 flow_callee_choice__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:228:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:233:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:237:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:254:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:259:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:263:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

void flow_callee_choice__iface() {
  p('fixture.dart:273:6 flow_callee_choice__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:284:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:289:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:293:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    this.f = r;
  }
}

void flow_callee_choice__field() {
  p('fixture.dart:303:6 flow_callee_choice__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:312:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:317:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:321:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return <int>[r];
}

void flow_callee_choice__elem() {
  p('fixture.dart:330:6 flow_callee_choice__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:338:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:343:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:347:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:356:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:363:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:370:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:376:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:380:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void ctrl_1__closure() {
  p('fixture.dart:389:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:392:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:397:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:401:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:418:7 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:423:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:427:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:437:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:448:8 CtxBoxC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:453:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:457:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:467:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:476:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:481:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:485:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:494:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__call': flow_invoke_arg__call, 'flow_invoke_arg__generic': flow_invoke_arg__generic, 'flow_invoke_arg__closure': flow_invoke_arg__closure, 'flow_invoke_arg__iface': flow_invoke_arg__iface, 'flow_invoke_arg__field': flow_invoke_arg__field, 'flow_invoke_arg__elem': flow_invoke_arg__elem, 'flow_callee_choice__call': flow_callee_choice__call, 'flow_callee_choice__generic': flow_callee_choice__generic, 'flow_callee_choice__closure': flow_callee_choice__closure, 'flow_callee_choice__iface': flow_callee_choice__iface, 'flow_callee_choice__field': flow_callee_choice__field, 'flow_callee_choice__elem': flow_callee_choice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
