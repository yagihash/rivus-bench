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
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_a__call() {
  p('fixture.dart:30:6 flow_switch_a__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_switch_a__generic() {
  p('fixture.dart:36:6 flow_switch_a__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:42:6 ctxGenE');
  final int ctxSrc = ctxP;
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_a__file() {
  p('fixture.dart:60:6 flow_switch_a__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_switch_a__pkg() {
  p('fixture.dart:66:6 flow_switch_a__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_switch_a__closure() {
  p('fixture.dart:72:6 flow_switch_a__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:75:17 func-lit');
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = 20;
      default:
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
    p('fixture.dart:99:8 CtxImplE.run');
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_switch_a__iface() {
  p('fixture.dart:117:6 flow_switch_a__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_switch_a__field() {
  p('fixture.dart:128:6 flow_switch_a__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_a__elem() {
  p('fixture.dart:149:6 flow_switch_a__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:169:6 ctxCallI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_scrutinee__call() {
  p('fixture.dart:186:6 flow_switch_scrutinee__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_switch_scrutinee__generic() {
  p('fixture.dart:192:6 flow_switch_scrutinee__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:198:6 ctxGenI');
  final int ctxSrc = ctxP;
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_scrutinee__file() {
  p('fixture.dart:216:6 flow_switch_scrutinee__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_switch_scrutinee__pkg() {
  p('fixture.dart:222:6 flow_switch_scrutinee__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_switch_scrutinee__closure() {
  p('fixture.dart:228:6 flow_switch_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:231:17 func-lit');
    int x;
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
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
    p('fixture.dart:255:8 CtxImplI.run');
    int x;
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_switch_scrutinee__iface() {
  p('fixture.dart:273:6 flow_switch_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_switch_scrutinee__field() {
  p('fixture.dart:284:6 flow_switch_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_scrutinee__elem() {
  p('fixture.dart:305:6 flow_switch_scrutinee__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:325:6 ctxCallC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:342:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:348:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:354:6 ctxGenC');
  final int ctxSrc = ctxP;
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:372:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:378:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:384:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:387:17 func-lit');
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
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
    p('fixture.dart:411:8 CtxImplC.run');
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:429:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:440:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:461:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:481:6 ctxCallSE');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_switch_a_string__call() {
  p('fixture.dart:498:6 flow_switch_a_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_switch_a_string__generic() {
  p('fixture.dart:504:6 flow_switch_a_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:510:6 ctxGenSE');
  final String ctxSrc = ctxP;
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_switch_a_string__file() {
  p('fixture.dart:528:6 flow_switch_a_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_switch_a_string__pkg() {
  p('fixture.dart:534:6 flow_switch_a_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_switch_a_string__closure() {
  p('fixture.dart:540:6 flow_switch_a_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:543:17 func-lit');
    String x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:567:8 CtxImplSE.run');
    String x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

void flow_switch_a_string__iface() {
  p('fixture.dart:585:6 flow_switch_a_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_switch_a_string__field() {
  p('fixture.dart:596:6 flow_switch_a_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_switch_a_string__elem() {
  p('fixture.dart:617:6 flow_switch_a_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:637:6 ctxCallSC');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:654:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:660:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:666:6 ctxGenSC');
  final String ctxSrc = ctxP;
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:684:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:690:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:696:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:699:17 func-lit');
    String x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = "c10";
      case >= 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:723:8 CtxImplSC.run');
    String x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = "c10";
      case >= 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:741:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:752:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:773:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:794:8 CtxMixinE.run');
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_switch_a__mixin() {
  p('fixture.dart:814:6 flow_switch_a__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:822:8 CtxMixinI.run');
    int x;
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_switch_scrutinee__mixin() {
  p('fixture.dart:842:6 flow_switch_scrutinee__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:850:8 CtxMixinC.run');
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:870:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:878:8 CtxMixinSE.run');
    String x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_switch_a_string__mixin() {
  p('fixture.dart:898:6 flow_switch_a_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:906:8 CtxMixinSC.run');
    String x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = "c10";
      case >= 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:926:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_switch_a__call': flow_switch_a__call, 'flow_switch_a__generic': flow_switch_a__generic, 'flow_switch_a__file': flow_switch_a__file, 'flow_switch_a__pkg': flow_switch_a__pkg, 'flow_switch_a__closure': flow_switch_a__closure, 'flow_switch_a__iface': flow_switch_a__iface, 'flow_switch_a__field': flow_switch_a__field, 'flow_switch_a__elem': flow_switch_a__elem, 'flow_switch_scrutinee__call': flow_switch_scrutinee__call, 'flow_switch_scrutinee__generic': flow_switch_scrutinee__generic, 'flow_switch_scrutinee__file': flow_switch_scrutinee__file, 'flow_switch_scrutinee__pkg': flow_switch_scrutinee__pkg, 'flow_switch_scrutinee__closure': flow_switch_scrutinee__closure, 'flow_switch_scrutinee__iface': flow_switch_scrutinee__iface, 'flow_switch_scrutinee__field': flow_switch_scrutinee__field, 'flow_switch_scrutinee__elem': flow_switch_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_switch_a_string__call': flow_switch_a_string__call, 'flow_switch_a_string__generic': flow_switch_a_string__generic, 'flow_switch_a_string__file': flow_switch_a_string__file, 'flow_switch_a_string__pkg': flow_switch_a_string__pkg, 'flow_switch_a_string__closure': flow_switch_a_string__closure, 'flow_switch_a_string__iface': flow_switch_a_string__iface, 'flow_switch_a_string__field': flow_switch_a_string__field, 'flow_switch_a_string__elem': flow_switch_a_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_switch_a__mixin': flow_switch_a__mixin, 'flow_switch_scrutinee__mixin': flow_switch_scrutinee__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_switch_a_string__mixin': flow_switch_a_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
