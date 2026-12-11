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
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_a__call() {
  p('fixture.dart:26:6 flow_guard_a__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_guard_a__generic() {
  p('fixture.dart:32:6 flow_guard_a__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:6 ctxGenE');
  final int ctxSrc = ctxP;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_a__file() {
  p('fixture.dart:52:6 flow_guard_a__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_guard_a__pkg() {
  p('fixture.dart:58:6 flow_guard_a__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_guard_a__closure() {
  p('fixture.dart:64:6 flow_guard_a__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:87:8 CtxImplE.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

void flow_guard_a__iface() {
  p('fixture.dart:101:6 flow_guard_a__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_guard_a__field() {
  p('fixture.dart:112:6 flow_guard_a__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_a__elem() {
  p('fixture.dart:129:6 flow_guard_a__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:145:6 ctxCallI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_scrutinee__call() {
  p('fixture.dart:158:6 flow_guard_scrutinee__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_guard_scrutinee__generic() {
  p('fixture.dart:164:6 flow_guard_scrutinee__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:170:6 ctxGenI');
  final int ctxSrc = ctxP;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_scrutinee__file() {
  p('fixture.dart:184:6 flow_guard_scrutinee__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_guard_scrutinee__pkg() {
  p('fixture.dart:190:6 flow_guard_scrutinee__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_guard_scrutinee__closure() {
  p('fixture.dart:196:6 flow_guard_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:199:17 func-lit');
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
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
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

void flow_guard_scrutinee__iface() {
  p('fixture.dart:233:6 flow_guard_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_guard_scrutinee__field() {
  p('fixture.dart:244:6 flow_guard_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_scrutinee__elem() {
  p('fixture.dart:261:6 flow_guard_scrutinee__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:277:6 ctxCallC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:290:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:296:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:302:6 ctxGenC');
  final int ctxSrc = ctxP;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:316:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:322:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:328:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:331:17 func-lit');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:351:8 CtxImplC.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:365:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:376:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:393:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:409:6 ctxCallSE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void flow_guard_a_string__call() {
  p('fixture.dart:422:6 flow_guard_a_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_guard_a_string__generic() {
  p('fixture.dart:428:6 flow_guard_a_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:434:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void flow_guard_a_string__file() {
  p('fixture.dart:448:6 flow_guard_a_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_guard_a_string__pkg() {
  p('fixture.dart:454:6 flow_guard_a_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_guard_a_string__closure() {
  p('fixture.dart:460:6 flow_guard_a_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:463:17 func-lit');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:483:8 CtxImplSE.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

void flow_guard_a_string__iface() {
  p('fixture.dart:497:6 flow_guard_a_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_guard_a_string__field() {
  p('fixture.dart:508:6 flow_guard_a_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void flow_guard_a_string__elem() {
  p('fixture.dart:525:6 flow_guard_a_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:541:6 ctxCallSC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:554:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:560:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:566:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:580:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:586:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:592:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:595:17 func-lit');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => "c10",
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:615:8 CtxImplSC.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => "c10",
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:629:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:640:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:657:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:674:8 CtxMixinE.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_guard_a__mixin() {
  p('fixture.dart:690:6 flow_guard_a__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:698:8 CtxMixinI.run');
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_guard_scrutinee__mixin() {
  p('fixture.dart:714:6 flow_guard_scrutinee__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:722:8 CtxMixinC.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:738:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:746:8 CtxMixinSE.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_guard_a_string__mixin() {
  p('fixture.dart:762:6 flow_guard_a_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:770:8 CtxMixinSC.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => "c10",
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:786:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_a__call': flow_guard_a__call, 'flow_guard_a__generic': flow_guard_a__generic, 'flow_guard_a__file': flow_guard_a__file, 'flow_guard_a__pkg': flow_guard_a__pkg, 'flow_guard_a__closure': flow_guard_a__closure, 'flow_guard_a__iface': flow_guard_a__iface, 'flow_guard_a__field': flow_guard_a__field, 'flow_guard_a__elem': flow_guard_a__elem, 'flow_guard_scrutinee__call': flow_guard_scrutinee__call, 'flow_guard_scrutinee__generic': flow_guard_scrutinee__generic, 'flow_guard_scrutinee__file': flow_guard_scrutinee__file, 'flow_guard_scrutinee__pkg': flow_guard_scrutinee__pkg, 'flow_guard_scrutinee__closure': flow_guard_scrutinee__closure, 'flow_guard_scrutinee__iface': flow_guard_scrutinee__iface, 'flow_guard_scrutinee__field': flow_guard_scrutinee__field, 'flow_guard_scrutinee__elem': flow_guard_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_guard_a_string__call': flow_guard_a_string__call, 'flow_guard_a_string__generic': flow_guard_a_string__generic, 'flow_guard_a_string__file': flow_guard_a_string__file, 'flow_guard_a_string__pkg': flow_guard_a_string__pkg, 'flow_guard_a_string__closure': flow_guard_a_string__closure, 'flow_guard_a_string__iface': flow_guard_a_string__iface, 'flow_guard_a_string__field': flow_guard_a_string__field, 'flow_guard_a_string__elem': flow_guard_a_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_guard_a__mixin': flow_guard_a__mixin, 'flow_guard_scrutinee__mixin': flow_guard_scrutinee__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_guard_a_string__mixin': flow_guard_a_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
