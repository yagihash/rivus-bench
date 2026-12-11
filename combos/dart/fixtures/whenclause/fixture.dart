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
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void flow_when_then__call() {
  p('fixture.dart:27:6 flow_when_then__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_when_then__generic() {
  p('fixture.dart:33:6 flow_when_then__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:6 ctxGenE');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void flow_when_then__file() {
  p('fixture.dart:54:6 flow_when_then__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_when_then__pkg() {
  p('fixture.dart:60:6 flow_when_then__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_when_then__closure() {
  p('fixture.dart:66:6 flow_when_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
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
    p('fixture.dart:90:8 CtxImplE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    sink(r);
  }
}

void flow_when_then__iface() {
  p('fixture.dart:105:6 flow_when_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_when_then__field() {
  p('fixture.dart:116:6 flow_when_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void flow_when_then__elem() {
  p('fixture.dart:134:6 flow_when_then__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:151:6 ctxCallI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_guard__call() {
  p('fixture.dart:165:6 flow_when_guard__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_when_guard__generic() {
  p('fixture.dart:171:6 flow_when_guard__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:177:6 ctxGenI');
  final int ctxSrc = ctxP;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_guard__file() {
  p('fixture.dart:192:6 flow_when_guard__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_when_guard__pkg() {
  p('fixture.dart:198:6 flow_when_guard__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_when_guard__closure() {
  p('fixture.dart:204:6 flow_when_guard__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:207:17 func-lit');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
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
    p('fixture.dart:228:8 CtxImplI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
  }
}

void flow_when_guard__iface() {
  p('fixture.dart:243:6 flow_when_guard__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_when_guard__field() {
  p('fixture.dart:254:6 flow_when_guard__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_guard__elem() {
  p('fixture.dart:272:6 flow_when_guard__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:289:6 ctxCallC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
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
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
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
    p('fixture.dart:366:8 CtxImplC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:410:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:427:6 ctxCallSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

void flow_when_then_string__call() {
  p('fixture.dart:441:6 flow_when_then_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_when_then_string__generic() {
  p('fixture.dart:447:6 flow_when_then_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:453:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

void flow_when_then_string__file() {
  p('fixture.dart:468:6 flow_when_then_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_when_then_string__pkg() {
  p('fixture.dart:474:6 flow_when_then_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_when_then_string__closure() {
  p('fixture.dart:480:6 flow_when_then_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:483:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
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
    p('fixture.dart:504:8 CtxImplSE.run');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    sinkString(r);
  }
}

void flow_when_then_string__iface() {
  p('fixture.dart:519:6 flow_when_then_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_when_then_string__field() {
  p('fixture.dart:530:6 flow_when_then_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

void flow_when_then_string__elem() {
  p('fixture.dart:548:6 flow_when_then_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:565:6 ctxCallSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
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
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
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
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = "c20";
      default:
        break;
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
    p('fixture.dart:642:8 CtxImplSC.run');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = "c20";
      default:
        break;
    }
    sinkString(r);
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
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:686:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:704:8 CtxMixinE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_when_then__mixin() {
  p('fixture.dart:721:6 flow_when_then__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:729:8 CtxMixinI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_when_guard__mixin() {
  p('fixture.dart:746:6 flow_when_guard__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:754:8 CtxMixinC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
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
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_when_then_string__mixin() {
  p('fixture.dart:796:6 flow_when_then_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:804:8 CtxMixinSC.run');
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = "c20";
      default:
        break;
    }
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:821:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_when_then__call': flow_when_then__call, 'flow_when_then__generic': flow_when_then__generic, 'flow_when_then__file': flow_when_then__file, 'flow_when_then__pkg': flow_when_then__pkg, 'flow_when_then__closure': flow_when_then__closure, 'flow_when_then__iface': flow_when_then__iface, 'flow_when_then__field': flow_when_then__field, 'flow_when_then__elem': flow_when_then__elem, 'flow_when_guard__call': flow_when_guard__call, 'flow_when_guard__generic': flow_when_guard__generic, 'flow_when_guard__file': flow_when_guard__file, 'flow_when_guard__pkg': flow_when_guard__pkg, 'flow_when_guard__closure': flow_when_guard__closure, 'flow_when_guard__iface': flow_when_guard__iface, 'flow_when_guard__field': flow_when_guard__field, 'flow_when_guard__elem': flow_when_guard__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_when_then_string__call': flow_when_then_string__call, 'flow_when_then_string__generic': flow_when_then_string__generic, 'flow_when_then_string__file': flow_when_then_string__file, 'flow_when_then_string__pkg': flow_when_then_string__pkg, 'flow_when_then_string__closure': flow_when_then_string__closure, 'flow_when_then_string__iface': flow_when_then_string__iface, 'flow_when_then_string__field': flow_when_then_string__field, 'flow_when_then_string__elem': flow_when_then_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_when_then__mixin': flow_when_then__mixin, 'flow_when_guard__mixin': flow_when_guard__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_when_then_string__mixin': flow_when_then_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
