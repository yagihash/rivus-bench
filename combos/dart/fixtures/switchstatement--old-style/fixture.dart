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
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case12__call() {
  p('fixture.dart:33:6 flow_old_case12__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_old_case12__generic() {
  p('fixture.dart:39:6 flow_old_case12__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case12__file() {
  p('fixture.dart:66:6 flow_old_case12__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_old_case12__pkg() {
  p('fixture.dart:72:6 flow_old_case12__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_old_case12__closure() {
  p('fixture.dart:78:6 flow_old_case12__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    var x = 0;
    final s = 40 & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = 20;
        break;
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
    p('fixture.dart:108:8 CtxImplE.run');
    var x = 0;
    final s = 40 & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_old_case12__iface() {
  p('fixture.dart:129:6 flow_old_case12__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_old_case12__field() {
  p('fixture.dart:140:6 flow_old_case12__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case12__elem() {
  p('fixture.dart:164:6 flow_old_case12__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:187:6 ctxCallI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_scrutinee__call() {
  p('fixture.dart:207:6 flow_old_scrutinee__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_old_scrutinee__generic() {
  p('fixture.dart:213:6 flow_old_scrutinee__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:219:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_scrutinee__file() {
  p('fixture.dart:240:6 flow_old_scrutinee__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_old_scrutinee__pkg() {
  p('fixture.dart:246:6 flow_old_scrutinee__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_old_scrutinee__closure() {
  p('fixture.dart:252:6 flow_old_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:255:17 func-lit');
    var x = 0;
    final s = ctxSrc & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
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
    p('fixture.dart:282:8 CtxImplI.run');
    var x = 0;
    final s = ctxSrc & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_old_scrutinee__iface() {
  p('fixture.dart:303:6 flow_old_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_old_scrutinee__field() {
  p('fixture.dart:314:6 flow_old_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_scrutinee__elem() {
  p('fixture.dart:338:6 flow_old_scrutinee__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:361:6 ctxCallC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:381:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:387:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:393:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:414:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:420:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:426:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:429:17 func-lit');
    var x = 0;
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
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
    p('fixture.dart:456:8 CtxImplC.run');
    var x = 0;
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:477:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:488:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:512:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:535:6 ctxCallSE');
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_old_case12_string__call() {
  p('fixture.dart:555:6 flow_old_case12_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_old_case12_string__generic() {
  p('fixture.dart:561:6 flow_old_case12_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:567:6 ctxGenSE');
  final String ctxSrc = ctxP;
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_old_case12_string__file() {
  p('fixture.dart:588:6 flow_old_case12_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_old_case12_string__pkg() {
  p('fixture.dart:594:6 flow_old_case12_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_old_case12_string__closure() {
  p('fixture.dart:600:6 flow_old_case12_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:603:17 func-lit');
    var x = "";
    final s = 40 & 3;
    final u = "c50";
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = "c20";
        break;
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
    p('fixture.dart:630:8 CtxImplSE.run');
    var x = "";
    final s = 40 & 3;
    final u = "c50";
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = "c20";
        break;
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

void flow_old_case12_string__iface() {
  p('fixture.dart:651:6 flow_old_case12_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_old_case12_string__field() {
  p('fixture.dart:662:6 flow_old_case12_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_old_case12_string__elem() {
  p('fixture.dart:686:6 flow_old_case12_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:709:6 ctxCallSC');
  var x = "";
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:729:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:735:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:741:6 ctxGenSC');
  final String ctxSrc = ctxP;
  var x = "";
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:762:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:768:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:774:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:777:17 func-lit');
    var x = "";
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = "c10";
        break;
      case 3:
        x = "c20";
        break;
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
    p('fixture.dart:804:8 CtxImplSC.run');
    var x = "";
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = "c10";
        break;
      case 3:
        x = "c20";
        break;
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:825:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:836:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "";
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:860:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "";
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:884:8 CtxMixinE.run');
    var x = 0;
    final s = 40 & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_old_case12__mixin() {
  p('fixture.dart:907:6 flow_old_case12__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:915:8 CtxMixinI.run');
    var x = 0;
    final s = ctxSrc & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_old_scrutinee__mixin() {
  p('fixture.dart:938:6 flow_old_scrutinee__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:946:8 CtxMixinC.run');
    var x = 0;
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:969:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:977:8 CtxMixinSE.run');
    var x = "";
    final s = 40 & 3;
    final u = "c50";
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = "c20";
        break;
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_old_case12_string__mixin() {
  p('fixture.dart:1000:6 flow_old_case12_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1008:8 CtxMixinSC.run');
    var x = "";
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = "c10";
        break;
      case 3:
        x = "c20";
        break;
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1031:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_case12__call': flow_old_case12__call, 'flow_old_case12__generic': flow_old_case12__generic, 'flow_old_case12__file': flow_old_case12__file, 'flow_old_case12__pkg': flow_old_case12__pkg, 'flow_old_case12__closure': flow_old_case12__closure, 'flow_old_case12__iface': flow_old_case12__iface, 'flow_old_case12__field': flow_old_case12__field, 'flow_old_case12__elem': flow_old_case12__elem, 'flow_old_scrutinee__call': flow_old_scrutinee__call, 'flow_old_scrutinee__generic': flow_old_scrutinee__generic, 'flow_old_scrutinee__file': flow_old_scrutinee__file, 'flow_old_scrutinee__pkg': flow_old_scrutinee__pkg, 'flow_old_scrutinee__closure': flow_old_scrutinee__closure, 'flow_old_scrutinee__iface': flow_old_scrutinee__iface, 'flow_old_scrutinee__field': flow_old_scrutinee__field, 'flow_old_scrutinee__elem': flow_old_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_old_case12_string__call': flow_old_case12_string__call, 'flow_old_case12_string__generic': flow_old_case12_string__generic, 'flow_old_case12_string__file': flow_old_case12_string__file, 'flow_old_case12_string__pkg': flow_old_case12_string__pkg, 'flow_old_case12_string__closure': flow_old_case12_string__closure, 'flow_old_case12_string__iface': flow_old_case12_string__iface, 'flow_old_case12_string__field': flow_old_case12_string__field, 'flow_old_case12_string__elem': flow_old_case12_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_old_case12__mixin': flow_old_case12__mixin, 'flow_old_scrutinee__mixin': flow_old_scrutinee__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_old_case12_string__mixin': flow_old_case12_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
