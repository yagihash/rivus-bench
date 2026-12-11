import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

void flow_guard_a__call() {
  p('fixture.dart:26:6 flow_guard_a__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_guard_a__generic() {
  p('fixture.dart:33:6 flow_guard_a__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:5 ctxGenE');
  final int ctxSrc = ctxP;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

void flow_guard_a__file() {
  p('fixture.dart:54:6 flow_guard_a__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_guard_a__pkg() {
  p('fixture.dart:61:6 flow_guard_a__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_guard_a__closure() {
  p('fixture.dart:68:6 flow_guard_a__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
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
    p('fixture.dart:92:7 CtxImplE.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    return x;
  }
}

void flow_guard_a__iface() {
  p('fixture.dart:106:6 flow_guard_a__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:117:8 CtxBoxE.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    this.f = x;
  }
}

void flow_guard_a__field() {
  p('fixture.dart:131:6 flow_guard_a__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:140:11 ctxElemE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return <int>[x];
}

void flow_guard_a__elem() {
  p('fixture.dart:153:6 flow_guard_a__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:161:5 ctxCallI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

void flow_guard_scrutinee__call() {
  p('fixture.dart:174:6 flow_guard_scrutinee__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_guard_scrutinee__generic() {
  p('fixture.dart:181:6 flow_guard_scrutinee__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:188:5 ctxGenI');
  final int ctxSrc = ctxP;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

void flow_guard_scrutinee__file() {
  p('fixture.dart:202:6 flow_guard_scrutinee__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_guard_scrutinee__pkg() {
  p('fixture.dart:209:6 flow_guard_scrutinee__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_guard_scrutinee__closure() {
  p('fixture.dart:216:6 flow_guard_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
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
    p('fixture.dart:240:7 CtxImplI.run');
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    return x;
  }
}

void flow_guard_scrutinee__iface() {
  p('fixture.dart:254:6 flow_guard_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:265:8 CtxBoxI.run');
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    this.f = x;
  }
}

void flow_guard_scrutinee__field() {
  p('fixture.dart:279:6 flow_guard_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:288:11 ctxElemI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return <int>[x];
}

void flow_guard_scrutinee__elem() {
  p('fixture.dart:301:6 flow_guard_scrutinee__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:309:5 ctxCallC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:322:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:329:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:336:5 ctxGenC');
  final int ctxSrc = ctxP;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:350:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:357:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:364:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:367:17 func-lit');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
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
    p('fixture.dart:388:7 CtxImplC.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:402:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:413:8 CtxBoxC.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:427:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:436:11 ctxElemC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:449:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:458:7 CtxMixinE.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_guard_a__mixin() {
  p('fixture.dart:474:6 flow_guard_a__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:483:7 CtxMixinI.run');
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_guard_scrutinee__mixin() {
  p('fixture.dart:499:6 flow_guard_scrutinee__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:508:7 CtxMixinC.run');
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:524:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_a__call': flow_guard_a__call, 'flow_guard_a__generic': flow_guard_a__generic, 'flow_guard_a__file': flow_guard_a__file, 'flow_guard_a__pkg': flow_guard_a__pkg, 'flow_guard_a__closure': flow_guard_a__closure, 'flow_guard_a__iface': flow_guard_a__iface, 'flow_guard_a__field': flow_guard_a__field, 'flow_guard_a__elem': flow_guard_a__elem, 'flow_guard_scrutinee__call': flow_guard_scrutinee__call, 'flow_guard_scrutinee__generic': flow_guard_scrutinee__generic, 'flow_guard_scrutinee__file': flow_guard_scrutinee__file, 'flow_guard_scrutinee__pkg': flow_guard_scrutinee__pkg, 'flow_guard_scrutinee__closure': flow_guard_scrutinee__closure, 'flow_guard_scrutinee__iface': flow_guard_scrutinee__iface, 'flow_guard_scrutinee__field': flow_guard_scrutinee__field, 'flow_guard_scrutinee__elem': flow_guard_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_guard_a__mixin': flow_guard_a__mixin, 'flow_guard_scrutinee__mixin': flow_guard_scrutinee__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
