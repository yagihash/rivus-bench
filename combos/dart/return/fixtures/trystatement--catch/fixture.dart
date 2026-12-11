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
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return x;
}

void flow_try_assign__call() {
  p('fixture.dart:29:6 flow_try_assign__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_try_assign__generic() {
  p('fixture.dart:36:6 flow_try_assign__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:5 ctxGenE');
  final int ctxSrc = ctxP;
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return x;
}

void flow_try_assign__file() {
  p('fixture.dart:60:6 flow_try_assign__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_try_assign__pkg() {
  p('fixture.dart:67:6 flow_try_assign__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_try_assign__closure() {
  p('fixture.dart:74:6 flow_try_assign__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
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
    p('fixture.dart:101:7 CtxImplE.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    return x;
  }
}

void flow_try_assign__iface() {
  p('fixture.dart:118:6 flow_try_assign__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:129:8 CtxBoxE.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    this.f = x;
  }
}

void flow_try_assign__field() {
  p('fixture.dart:146:6 flow_try_assign__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemE');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return <int>[x];
}

void flow_try_assign__elem() {
  p('fixture.dart:171:6 flow_try_assign__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:179:5 ctxCallI');
  int x;
  final c = ctxSrc;
  final u = 50;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return x;
}

void flow_try_cond__call() {
  p('fixture.dart:195:6 flow_try_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_try_cond__generic() {
  p('fixture.dart:202:6 flow_try_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:209:5 ctxGenI');
  final int ctxSrc = ctxP;
  int x;
  final c = ctxSrc;
  final u = 50;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return x;
}

void flow_try_cond__file() {
  p('fixture.dart:226:6 flow_try_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_try_cond__pkg() {
  p('fixture.dart:233:6 flow_try_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_try_cond__closure() {
  p('fixture.dart:240:6 flow_try_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:243:17 func-lit');
    int x;
    final c = ctxSrc;
    final u = 50;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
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
    p('fixture.dart:267:7 CtxImplI.run');
    int x;
    final c = ctxSrc;
    final u = 50;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    return x;
  }
}

void flow_try_cond__iface() {
  p('fixture.dart:284:6 flow_try_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:295:8 CtxBoxI.run');
    int x;
    final c = ctxSrc;
    final u = 50;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    this.f = x;
  }
}

void flow_try_cond__field() {
  p('fixture.dart:312:6 flow_try_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:321:11 ctxElemI');
  int x;
  final c = ctxSrc;
  final u = 50;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return <int>[x];
}

void flow_try_cond__elem() {
  p('fixture.dart:337:6 flow_try_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:345:5 ctxCallC');
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:361:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:368:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:375:5 ctxGenC');
  final int ctxSrc = ctxP;
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:392:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:399:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:406:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:409:17 func-lit');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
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
    p('fixture.dart:433:7 CtxImplC.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:450:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:461:8 CtxBoxC.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:478:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:487:11 ctxElemC');
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:503:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:512:7 CtxMixinE.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_try_assign__mixin() {
  p('fixture.dart:531:6 flow_try_assign__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:540:7 CtxMixinI.run');
    int x;
    final c = ctxSrc;
    final u = 50;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_try_cond__mixin() {
  p('fixture.dart:559:6 flow_try_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:568:7 CtxMixinC.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:587:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_try_assign__call': flow_try_assign__call, 'flow_try_assign__generic': flow_try_assign__generic, 'flow_try_assign__file': flow_try_assign__file, 'flow_try_assign__pkg': flow_try_assign__pkg, 'flow_try_assign__closure': flow_try_assign__closure, 'flow_try_assign__iface': flow_try_assign__iface, 'flow_try_assign__field': flow_try_assign__field, 'flow_try_assign__elem': flow_try_assign__elem, 'flow_try_cond__call': flow_try_cond__call, 'flow_try_cond__generic': flow_try_cond__generic, 'flow_try_cond__file': flow_try_cond__file, 'flow_try_cond__pkg': flow_try_cond__pkg, 'flow_try_cond__closure': flow_try_cond__closure, 'flow_try_cond__iface': flow_try_cond__iface, 'flow_try_cond__field': flow_try_cond__field, 'flow_try_cond__elem': flow_try_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_try_assign__mixin': flow_try_assign__mixin, 'flow_try_cond__mixin': flow_try_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
