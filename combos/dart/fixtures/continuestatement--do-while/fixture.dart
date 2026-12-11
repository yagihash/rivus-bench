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
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_after__call() {
  p('fixture.dart:29:6 flow_continue_do_after__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_continue_do_after__generic() {
  p('fixture.dart:35:6 flow_continue_do_after__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_after__file() {
  p('fixture.dart:58:6 flow_continue_do_after__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_continue_do_after__pkg() {
  p('fixture.dart:64:6 flow_continue_do_after__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_continue_do_after__closure() {
  p('fixture.dart:70:6 flow_continue_do_after__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:96:8 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sink(x);
  }
}

void flow_continue_do_after__iface() {
  p('fixture.dart:113:6 flow_continue_do_after__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_continue_do_after__field() {
  p('fixture.dart:124:6 flow_continue_do_after__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_after__elem() {
  p('fixture.dart:144:6 flow_continue_do_after__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:163:6 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_cond__call() {
  p('fixture.dart:179:6 flow_continue_do_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_continue_do_cond__generic() {
  p('fixture.dart:185:6 flow_continue_do_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:191:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_cond__file() {
  p('fixture.dart:208:6 flow_continue_do_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_continue_do_cond__pkg() {
  p('fixture.dart:214:6 flow_continue_do_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_continue_do_cond__closure() {
  p('fixture.dart:220:6 flow_continue_do_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:223:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:246:8 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  }
}

void flow_continue_do_cond__iface() {
  p('fixture.dart:263:6 flow_continue_do_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_continue_do_cond__field() {
  p('fixture.dart:274:6 flow_continue_do_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_cond__elem() {
  p('fixture.dart:294:6 flow_continue_do_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:313:6 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:329:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:335:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:341:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:358:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:364:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:370:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:373:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:396:8 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:413:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:424:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:444:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:463:6 ctxCallSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

void flow_continue_do_after_string__call() {
  p('fixture.dart:479:6 flow_continue_do_after_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_continue_do_after_string__generic() {
  p('fixture.dart:485:6 flow_continue_do_after_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:491:6 ctxGenSE');
  final String ctxSrc = ctxP;
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

void flow_continue_do_after_string__file() {
  p('fixture.dart:508:6 flow_continue_do_after_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_continue_do_after_string__pkg() {
  p('fixture.dart:514:6 flow_continue_do_after_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_continue_do_after_string__closure() {
  p('fixture.dart:520:6 flow_continue_do_after_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:523:17 func-lit');
    var x = "c10";
    final c = 30;
    final u = "c40";
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:546:8 CtxImplSE.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sinkString(x);
  }
}

void flow_continue_do_after_string__iface() {
  p('fixture.dart:563:6 flow_continue_do_after_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_continue_do_after_string__field() {
  p('fixture.dart:574:6 flow_continue_do_after_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

void flow_continue_do_after_string__elem() {
  p('fixture.dart:594:6 flow_continue_do_after_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:613:6 ctxCallSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:629:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:635:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:641:6 ctxGenSC');
  final String ctxSrc = ctxP;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:658:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:664:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:670:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:673:17 func-lit');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = "c20";
    } while (n < 2);
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:696:8 CtxImplSC.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = "c20";
    } while (n < 2);
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:713:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:724:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:744:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:764:8 CtxMixinE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_continue_do_after__mixin() {
  p('fixture.dart:783:6 flow_continue_do_after__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:791:8 CtxMixinI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_continue_do_cond__mixin() {
  p('fixture.dart:810:6 flow_continue_do_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:818:8 CtxMixinC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:837:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:845:8 CtxMixinSE.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_continue_do_after_string__mixin() {
  p('fixture.dart:864:6 flow_continue_do_after_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:872:8 CtxMixinSC.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = "c20";
    } while (n < 2);
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:891:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_do_after__call': flow_continue_do_after__call, 'flow_continue_do_after__generic': flow_continue_do_after__generic, 'flow_continue_do_after__file': flow_continue_do_after__file, 'flow_continue_do_after__pkg': flow_continue_do_after__pkg, 'flow_continue_do_after__closure': flow_continue_do_after__closure, 'flow_continue_do_after__iface': flow_continue_do_after__iface, 'flow_continue_do_after__field': flow_continue_do_after__field, 'flow_continue_do_after__elem': flow_continue_do_after__elem, 'flow_continue_do_cond__call': flow_continue_do_cond__call, 'flow_continue_do_cond__generic': flow_continue_do_cond__generic, 'flow_continue_do_cond__file': flow_continue_do_cond__file, 'flow_continue_do_cond__pkg': flow_continue_do_cond__pkg, 'flow_continue_do_cond__closure': flow_continue_do_cond__closure, 'flow_continue_do_cond__iface': flow_continue_do_cond__iface, 'flow_continue_do_cond__field': flow_continue_do_cond__field, 'flow_continue_do_cond__elem': flow_continue_do_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_continue_do_after_string__call': flow_continue_do_after_string__call, 'flow_continue_do_after_string__generic': flow_continue_do_after_string__generic, 'flow_continue_do_after_string__file': flow_continue_do_after_string__file, 'flow_continue_do_after_string__pkg': flow_continue_do_after_string__pkg, 'flow_continue_do_after_string__closure': flow_continue_do_after_string__closure, 'flow_continue_do_after_string__iface': flow_continue_do_after_string__iface, 'flow_continue_do_after_string__field': flow_continue_do_after_string__field, 'flow_continue_do_after_string__elem': flow_continue_do_after_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_continue_do_after__mixin': flow_continue_do_after__mixin, 'flow_continue_do_cond__mixin': flow_continue_do_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_continue_do_after_string__mixin': flow_continue_do_after_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
