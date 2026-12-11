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
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_first__call() {
  p('fixture.dart:27:6 flow_forpat_first__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_forpat_first__generic() {
  p('fixture.dart:33:6 flow_forpat_first__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_first__file() {
  p('fixture.dart:54:6 flow_forpat_first__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_forpat_first__pkg() {
  p('fixture.dart:60:6 flow_forpat_first__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_forpat_first__closure() {
  p('fixture.dart:66:6 flow_forpat_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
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
    p('fixture.dart:90:8 CtxImplE.run');
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

void flow_forpat_first__iface() {
  p('fixture.dart:105:6 flow_forpat_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_forpat_first__field() {
  p('fixture.dart:116:6 flow_forpat_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_first__elem() {
  p('fixture.dart:134:6 flow_forpat_first__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:151:6 ctxCallI');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_cond__call() {
  p('fixture.dart:165:6 flow_forpat_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_forpat_cond__generic() {
  p('fixture.dart:171:6 flow_forpat_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:177:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_cond__file() {
  p('fixture.dart:192:6 flow_forpat_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_forpat_cond__pkg() {
  p('fixture.dart:198:6 flow_forpat_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_forpat_cond__closure() {
  p('fixture.dart:204:6 flow_forpat_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:207:17 func-lit');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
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
    p('fixture.dart:228:8 CtxImplI.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

void flow_forpat_cond__iface() {
  p('fixture.dart:243:6 flow_forpat_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_forpat_cond__field() {
  p('fixture.dart:254:6 flow_forpat_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_cond__elem() {
  p('fixture.dart:272:6 flow_forpat_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:289:6 ctxCallC');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:303:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:309:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:315:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:330:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:336:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:342:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:345:17 func-lit');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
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
    p('fixture.dart:366:8 CtxImplC.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:381:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:392:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:410:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:427:6 ctxCallSE');
  var x = "c30";
  final a = ctxSrc;
  final b = "c20";
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forpat_first_string__call() {
  p('fixture.dart:441:6 flow_forpat_first_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_forpat_first_string__generic() {
  p('fixture.dart:447:6 flow_forpat_first_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:453:6 ctxGenSE');
  final String ctxSrc = ctxP;
  var x = "c30";
  final a = ctxSrc;
  final b = "c20";
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forpat_first_string__file() {
  p('fixture.dart:468:6 flow_forpat_first_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_forpat_first_string__pkg() {
  p('fixture.dart:474:6 flow_forpat_first_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_forpat_first_string__closure() {
  p('fixture.dart:480:6 flow_forpat_first_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:483:17 func-lit');
    var x = "c30";
    final a = ctxSrc;
    final b = "c20";
    final c = 40;
    final u = "c50";
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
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
    p('fixture.dart:504:8 CtxImplSE.run');
    var x = "c30";
    final a = ctxSrc;
    final b = "c20";
    final c = 40;
    final u = "c50";
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sinkString(x);
  }
}

void flow_forpat_first_string__iface() {
  p('fixture.dart:519:6 flow_forpat_first_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_forpat_first_string__field() {
  p('fixture.dart:530:6 flow_forpat_first_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c30";
  final a = ctxSrc;
  final b = "c20";
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forpat_first_string__elem() {
  p('fixture.dart:548:6 flow_forpat_first_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c30";
  final a = ctxSrc;
  final b = "c20";
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:565:6 ctxCallSC');
  var x = "c30";
  final a = "c10";
  final b = "c20";
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:579:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:585:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:591:6 ctxGenSC');
  final String ctxSrc = ctxP;
  var x = "c30";
  final a = "c10";
  final b = "c20";
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:606:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:612:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:618:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:621:17 func-lit');
    var x = "c30";
    final a = "c10";
    final b = "c20";
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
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
    p('fixture.dart:642:8 CtxImplSC.run');
    var x = "c30";
    final a = "c10";
    final b = "c20";
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:657:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:668:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c30";
  final a = "c10";
  final b = "c20";
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:686:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c30";
  final a = "c10";
  final b = "c20";
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:704:8 CtxMixinE.run');
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_forpat_first__mixin() {
  p('fixture.dart:721:6 flow_forpat_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:729:8 CtxMixinI.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_forpat_cond__mixin() {
  p('fixture.dart:746:6 flow_forpat_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:754:8 CtxMixinC.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:771:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:779:8 CtxMixinSE.run');
    var x = "c30";
    final a = ctxSrc;
    final b = "c20";
    final c = 40;
    final u = "c50";
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_forpat_first_string__mixin() {
  p('fixture.dart:796:6 flow_forpat_first_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:804:8 CtxMixinSC.run');
    var x = "c30";
    final a = "c10";
    final b = "c20";
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:821:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forpat_first__call': flow_forpat_first__call, 'flow_forpat_first__generic': flow_forpat_first__generic, 'flow_forpat_first__file': flow_forpat_first__file, 'flow_forpat_first__pkg': flow_forpat_first__pkg, 'flow_forpat_first__closure': flow_forpat_first__closure, 'flow_forpat_first__iface': flow_forpat_first__iface, 'flow_forpat_first__field': flow_forpat_first__field, 'flow_forpat_first__elem': flow_forpat_first__elem, 'flow_forpat_cond__call': flow_forpat_cond__call, 'flow_forpat_cond__generic': flow_forpat_cond__generic, 'flow_forpat_cond__file': flow_forpat_cond__file, 'flow_forpat_cond__pkg': flow_forpat_cond__pkg, 'flow_forpat_cond__closure': flow_forpat_cond__closure, 'flow_forpat_cond__iface': flow_forpat_cond__iface, 'flow_forpat_cond__field': flow_forpat_cond__field, 'flow_forpat_cond__elem': flow_forpat_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_forpat_first_string__call': flow_forpat_first_string__call, 'flow_forpat_first_string__generic': flow_forpat_first_string__generic, 'flow_forpat_first_string__file': flow_forpat_first_string__file, 'flow_forpat_first_string__pkg': flow_forpat_first_string__pkg, 'flow_forpat_first_string__closure': flow_forpat_first_string__closure, 'flow_forpat_first_string__iface': flow_forpat_first_string__iface, 'flow_forpat_first_string__field': flow_forpat_first_string__field, 'flow_forpat_first_string__elem': flow_forpat_first_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_forpat_first__mixin': flow_forpat_first__mixin, 'flow_forpat_cond__mixin': flow_forpat_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_forpat_first_string__mixin': flow_forpat_first_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
