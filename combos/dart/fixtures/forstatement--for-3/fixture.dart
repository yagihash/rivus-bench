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
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

void flow_for3_body__call() {
  p('fixture.dart:24:6 flow_for3_body__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_for3_body__generic() {
  p('fixture.dart:30:6 flow_for3_body__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

void flow_for3_body__file() {
  p('fixture.dart:48:6 flow_for3_body__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_for3_body__pkg() {
  p('fixture.dart:54:6 flow_for3_body__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_for3_body__closure() {
  p('fixture.dart:60:6 flow_for3_body__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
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
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    sink(x);
  }
}

void flow_for3_body__iface() {
  p('fixture.dart:93:6 flow_for3_body__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_for3_body__field() {
  p('fixture.dart:104:6 flow_for3_body__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

void flow_for3_body__elem() {
  p('fixture.dart:119:6 flow_for3_body__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:133:6 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void flow_for3_cond__call() {
  p('fixture.dart:144:6 flow_for3_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_for3_cond__generic() {
  p('fixture.dart:150:6 flow_for3_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:156:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void flow_for3_cond__file() {
  p('fixture.dart:168:6 flow_for3_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_for3_cond__pkg() {
  p('fixture.dart:174:6 flow_for3_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_for3_cond__closure() {
  p('fixture.dart:180:6 flow_for3_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:183:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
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
    p('fixture.dart:201:8 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    sink(x);
  }
}

void flow_for3_cond__iface() {
  p('fixture.dart:213:6 flow_for3_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_for3_cond__field() {
  p('fixture.dart:224:6 flow_for3_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void flow_for3_cond__elem() {
  p('fixture.dart:239:6 flow_for3_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:253:6 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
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
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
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
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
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
    p('fixture.dart:321:8 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    sink(x);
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
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:359:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:373:6 ctxCallSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

void flow_for3_body_string__call() {
  p('fixture.dart:384:6 flow_for3_body_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_for3_body_string__generic() {
  p('fixture.dart:390:6 flow_for3_body_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:396:6 ctxGenSE');
  final String ctxSrc = ctxP;
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

void flow_for3_body_string__file() {
  p('fixture.dart:408:6 flow_for3_body_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_for3_body_string__pkg() {
  p('fixture.dart:414:6 flow_for3_body_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_for3_body_string__closure() {
  p('fixture.dart:420:6 flow_for3_body_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:423:17 func-lit');
    var x = "c10";
    final c = 30;
    final u = "c40";
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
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
    p('fixture.dart:441:8 CtxImplSE.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

void flow_for3_body_string__iface() {
  p('fixture.dart:453:6 flow_for3_body_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_for3_body_string__field() {
  p('fixture.dart:464:6 flow_for3_body_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

void flow_for3_body_string__elem() {
  p('fixture.dart:479:6 flow_for3_body_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:493:6 ctxCallSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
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
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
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
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = "c20";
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
    p('fixture.dart:561:8 CtxImplSC.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = "c20";
    }
    sinkString(x);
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
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:599:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:614:8 CtxMixinE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_for3_body__mixin() {
  p('fixture.dart:628:6 flow_for3_body__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:636:8 CtxMixinI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_for3_cond__mixin() {
  p('fixture.dart:650:6 flow_for3_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:658:8 CtxMixinC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    sink(x);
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
    var x = "c10";
    final c = 30;
    final u = "c40";
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_for3_body_string__mixin() {
  p('fixture.dart:694:6 flow_for3_body_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:702:8 CtxMixinSC.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = "c20";
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:716:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for3_body__call': flow_for3_body__call, 'flow_for3_body__generic': flow_for3_body__generic, 'flow_for3_body__file': flow_for3_body__file, 'flow_for3_body__pkg': flow_for3_body__pkg, 'flow_for3_body__closure': flow_for3_body__closure, 'flow_for3_body__iface': flow_for3_body__iface, 'flow_for3_body__field': flow_for3_body__field, 'flow_for3_body__elem': flow_for3_body__elem, 'flow_for3_cond__call': flow_for3_cond__call, 'flow_for3_cond__generic': flow_for3_cond__generic, 'flow_for3_cond__file': flow_for3_cond__file, 'flow_for3_cond__pkg': flow_for3_cond__pkg, 'flow_for3_cond__closure': flow_for3_cond__closure, 'flow_for3_cond__iface': flow_for3_cond__iface, 'flow_for3_cond__field': flow_for3_cond__field, 'flow_for3_cond__elem': flow_for3_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_for3_body_string__call': flow_for3_body_string__call, 'flow_for3_body_string__generic': flow_for3_body_string__generic, 'flow_for3_body_string__file': flow_for3_body_string__file, 'flow_for3_body_string__pkg': flow_for3_body_string__pkg, 'flow_for3_body_string__closure': flow_for3_body_string__closure, 'flow_for3_body_string__iface': flow_for3_body_string__iface, 'flow_for3_body_string__field': flow_for3_body_string__field, 'flow_for3_body_string__elem': flow_for3_body_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_for3_body__mixin': flow_for3_body__mixin, 'flow_for3_cond__mixin': flow_for3_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_for3_body_string__mixin': flow_for3_body_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
