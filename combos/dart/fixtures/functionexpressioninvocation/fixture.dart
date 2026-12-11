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

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:499:6 ctxCallSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:504:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:508:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void flow_invoke_arg_string__call() {
  p('fixture.dart:517:6 flow_invoke_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_invoke_arg_string__generic() {
  p('fixture.dart:523:6 flow_invoke_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:529:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:535:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:539:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void flow_invoke_arg_string__file() {
  p('fixture.dart:548:6 flow_invoke_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_invoke_arg_string__pkg() {
  p('fixture.dart:554:6 flow_invoke_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_invoke_arg_string__closure() {
  p('fixture.dart:560:6 flow_invoke_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:563:17 func-lit');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:568:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:572:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:588:8 CtxImplSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:593:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:597:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

void flow_invoke_arg_string__iface() {
  p('fixture.dart:607:6 flow_invoke_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_invoke_arg_string__field() {
  p('fixture.dart:618:6 flow_invoke_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:627:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:631:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void flow_invoke_arg_string__elem() {
  p('fixture.dart:640:6 flow_invoke_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:648:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:652:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:661:6 ctxCallSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:666:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:670:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:679:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:685:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:691:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:697:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:701:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:710:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:716:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:722:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:725:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:730:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:734:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:750:8 CtxImplSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:755:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:759:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:769:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:780:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:789:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:793:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:802:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:810:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:814:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:824:8 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:829:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:833:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_invoke_arg__mixin() {
  p('fixture.dart:845:6 flow_invoke_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:853:8 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:858:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:862:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_callee_choice__mixin() {
  p('fixture.dart:874:6 flow_callee_choice__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:882:8 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:887:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:891:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:903:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:911:8 CtxMixinSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:916:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:920:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_invoke_arg_string__mixin() {
  p('fixture.dart:932:6 flow_invoke_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:940:8 CtxMixinSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:945:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:949:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:961:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__call': flow_invoke_arg__call, 'flow_invoke_arg__generic': flow_invoke_arg__generic, 'flow_invoke_arg__file': flow_invoke_arg__file, 'flow_invoke_arg__pkg': flow_invoke_arg__pkg, 'flow_invoke_arg__closure': flow_invoke_arg__closure, 'flow_invoke_arg__iface': flow_invoke_arg__iface, 'flow_invoke_arg__field': flow_invoke_arg__field, 'flow_invoke_arg__elem': flow_invoke_arg__elem, 'flow_callee_choice__call': flow_callee_choice__call, 'flow_callee_choice__generic': flow_callee_choice__generic, 'flow_callee_choice__file': flow_callee_choice__file, 'flow_callee_choice__pkg': flow_callee_choice__pkg, 'flow_callee_choice__closure': flow_callee_choice__closure, 'flow_callee_choice__iface': flow_callee_choice__iface, 'flow_callee_choice__field': flow_callee_choice__field, 'flow_callee_choice__elem': flow_callee_choice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_invoke_arg_string__call': flow_invoke_arg_string__call, 'flow_invoke_arg_string__generic': flow_invoke_arg_string__generic, 'flow_invoke_arg_string__file': flow_invoke_arg_string__file, 'flow_invoke_arg_string__pkg': flow_invoke_arg_string__pkg, 'flow_invoke_arg_string__closure': flow_invoke_arg_string__closure, 'flow_invoke_arg_string__iface': flow_invoke_arg_string__iface, 'flow_invoke_arg_string__field': flow_invoke_arg_string__field, 'flow_invoke_arg_string__elem': flow_invoke_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_invoke_arg__mixin': flow_invoke_arg__mixin, 'flow_callee_choice__mixin': flow_callee_choice__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_invoke_arg_string__mixin': flow_invoke_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
