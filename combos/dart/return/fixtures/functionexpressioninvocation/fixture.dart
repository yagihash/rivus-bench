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
  return r;
}

void flow_invoke_arg__call() {
  p('fixture.dart:31:6 flow_invoke_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_invoke_arg__generic() {
  p('fixture.dart:38:6 flow_invoke_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:51:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:55:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void flow_invoke_arg__file() {
  p('fixture.dart:64:6 flow_invoke_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_invoke_arg__pkg() {
  p('fixture.dart:71:6 flow_invoke_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_invoke_arg__closure() {
  p('fixture.dart:78:6 flow_invoke_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:86:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:90:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:107:7 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:112:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:116:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

void flow_invoke_arg__iface() {
  p('fixture.dart:126:6 flow_invoke_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:137:8 CtxBoxE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:142:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:146:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    this.f = r;
  }
}

void flow_invoke_arg__field() {
  p('fixture.dart:156:6 flow_invoke_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:165:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:170:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:174:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return <int>[r];
}

void flow_invoke_arg__elem() {
  p('fixture.dart:183:6 flow_invoke_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:191:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:196:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:200:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void flow_callee_choice__call() {
  p('fixture.dart:209:6 flow_callee_choice__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_callee_choice__generic() {
  p('fixture.dart:216:6 flow_callee_choice__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:223:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:229:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:233:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void flow_callee_choice__file() {
  p('fixture.dart:242:6 flow_callee_choice__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_callee_choice__pkg() {
  p('fixture.dart:249:6 flow_callee_choice__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_callee_choice__closure() {
  p('fixture.dart:256:6 flow_callee_choice__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:259:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:264:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:268:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:285:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:290:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:294:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

void flow_callee_choice__iface() {
  p('fixture.dart:304:6 flow_callee_choice__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:315:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:320:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:324:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    this.f = r;
  }
}

void flow_callee_choice__field() {
  p('fixture.dart:334:6 flow_callee_choice__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:343:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:348:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:352:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return <int>[r];
}

void flow_callee_choice__elem() {
  p('fixture.dart:361:6 flow_callee_choice__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:369:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:374:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:378:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:387:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:394:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:401:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:407:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:411:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:420:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:427:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:434:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:437:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:442:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:446:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:463:7 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:468:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:472:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:482:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:493:8 CtxBoxC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:498:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:502:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:512:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:521:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:526:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:530:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:539:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:548:7 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:553:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:557:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_invoke_arg__mixin() {
  p('fixture.dart:569:6 flow_invoke_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:578:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:583:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:587:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_callee_choice__mixin() {
  p('fixture.dart:599:6 flow_callee_choice__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:608:7 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:613:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:617:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:629:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__call': flow_invoke_arg__call, 'flow_invoke_arg__generic': flow_invoke_arg__generic, 'flow_invoke_arg__file': flow_invoke_arg__file, 'flow_invoke_arg__pkg': flow_invoke_arg__pkg, 'flow_invoke_arg__closure': flow_invoke_arg__closure, 'flow_invoke_arg__iface': flow_invoke_arg__iface, 'flow_invoke_arg__field': flow_invoke_arg__field, 'flow_invoke_arg__elem': flow_invoke_arg__elem, 'flow_callee_choice__call': flow_callee_choice__call, 'flow_callee_choice__generic': flow_callee_choice__generic, 'flow_callee_choice__file': flow_callee_choice__file, 'flow_callee_choice__pkg': flow_callee_choice__pkg, 'flow_callee_choice__closure': flow_callee_choice__closure, 'flow_callee_choice__iface': flow_callee_choice__iface, 'flow_callee_choice__field': flow_callee_choice__field, 'flow_callee_choice__elem': flow_callee_choice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_invoke_arg__mixin': flow_invoke_arg__mixin, 'flow_callee_choice__mixin': flow_callee_choice__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
