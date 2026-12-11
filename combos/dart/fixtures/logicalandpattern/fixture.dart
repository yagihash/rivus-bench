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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void flow_andpat_then__call() {
  p('fixture.dart:24:6 flow_andpat_then__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_andpat_then__generic() {
  p('fixture.dart:30:6 flow_andpat_then__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:6 ctxGenE');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void flow_andpat_then__file() {
  p('fixture.dart:48:6 flow_andpat_then__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_andpat_then__pkg() {
  p('fixture.dart:54:6 flow_andpat_then__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_andpat_then__closure() {
  p('fixture.dart:60:6 flow_andpat_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:81:8 CtxImplE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sink(r);
  }
}

void flow_andpat_then__iface() {
  p('fixture.dart:93:6 flow_andpat_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_andpat_then__field() {
  p('fixture.dart:104:6 flow_andpat_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void flow_andpat_then__elem() {
  p('fixture.dart:119:6 flow_andpat_then__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:133:6 ctxCallI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_decide__call() {
  p('fixture.dart:144:6 flow_andpat_decide__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_andpat_decide__generic() {
  p('fixture.dart:150:6 flow_andpat_decide__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:156:6 ctxGenI');
  final int ctxSrc = ctxP;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_decide__file() {
  p('fixture.dart:168:6 flow_andpat_decide__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_andpat_decide__pkg() {
  p('fixture.dart:174:6 flow_andpat_decide__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_andpat_decide__closure() {
  p('fixture.dart:180:6 flow_andpat_decide__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:183:17 func-lit');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:201:8 CtxImplI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

void flow_andpat_decide__iface() {
  p('fixture.dart:213:6 flow_andpat_decide__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_andpat_decide__field() {
  p('fixture.dart:224:6 flow_andpat_decide__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_decide__elem() {
  p('fixture.dart:239:6 flow_andpat_decide__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:253:6 ctxCallC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:264:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:270:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:276:6 ctxGenC');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:288:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:294:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:300:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:303:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:321:8 CtxImplC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:333:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:344:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:359:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:373:6 ctxCallSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

void flow_andpat_then_string__call() {
  p('fixture.dart:384:6 flow_andpat_then_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_andpat_then_string__generic() {
  p('fixture.dart:390:6 flow_andpat_then_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:396:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

void flow_andpat_then_string__file() {
  p('fixture.dart:408:6 flow_andpat_then_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_andpat_then_string__pkg() {
  p('fixture.dart:414:6 flow_andpat_then_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_andpat_then_string__closure() {
  p('fixture.dart:420:6 flow_andpat_then_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:423:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:441:8 CtxImplSE.run');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sinkString(r);
  }
}

void flow_andpat_then_string__iface() {
  p('fixture.dart:453:6 flow_andpat_then_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_andpat_then_string__field() {
  p('fixture.dart:464:6 flow_andpat_then_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

void flow_andpat_then_string__elem() {
  p('fixture.dart:479:6 flow_andpat_then_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:493:6 ctxCallSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:504:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:510:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:516:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:528:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:534:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:540:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:543:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = "c20";
    }
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:561:8 CtxImplSC.run');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = "c20";
    }
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:573:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:584:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:599:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:614:8 CtxMixinE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_andpat_then__mixin() {
  p('fixture.dart:628:6 flow_andpat_then__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:636:8 CtxMixinI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_andpat_decide__mixin() {
  p('fixture.dart:650:6 flow_andpat_decide__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:658:8 CtxMixinC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:672:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:680:8 CtxMixinSE.run');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_andpat_then_string__mixin() {
  p('fixture.dart:694:6 flow_andpat_then_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:702:8 CtxMixinSC.run');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = "c20";
    }
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:716:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_andpat_then__call': flow_andpat_then__call, 'flow_andpat_then__generic': flow_andpat_then__generic, 'flow_andpat_then__file': flow_andpat_then__file, 'flow_andpat_then__pkg': flow_andpat_then__pkg, 'flow_andpat_then__closure': flow_andpat_then__closure, 'flow_andpat_then__iface': flow_andpat_then__iface, 'flow_andpat_then__field': flow_andpat_then__field, 'flow_andpat_then__elem': flow_andpat_then__elem, 'flow_andpat_decide__call': flow_andpat_decide__call, 'flow_andpat_decide__generic': flow_andpat_decide__generic, 'flow_andpat_decide__file': flow_andpat_decide__file, 'flow_andpat_decide__pkg': flow_andpat_decide__pkg, 'flow_andpat_decide__closure': flow_andpat_decide__closure, 'flow_andpat_decide__iface': flow_andpat_decide__iface, 'flow_andpat_decide__field': flow_andpat_decide__field, 'flow_andpat_decide__elem': flow_andpat_decide__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_andpat_then_string__call': flow_andpat_then_string__call, 'flow_andpat_then_string__generic': flow_andpat_then_string__generic, 'flow_andpat_then_string__file': flow_andpat_then_string__file, 'flow_andpat_then_string__pkg': flow_andpat_then_string__pkg, 'flow_andpat_then_string__closure': flow_andpat_then_string__closure, 'flow_andpat_then_string__iface': flow_andpat_then_string__iface, 'flow_andpat_then_string__field': flow_andpat_then_string__field, 'flow_andpat_then_string__elem': flow_andpat_then_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_andpat_then__mixin': flow_andpat_then__mixin, 'flow_andpat_decide__mixin': flow_andpat_decide__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_andpat_then_string__mixin': flow_andpat_then_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
