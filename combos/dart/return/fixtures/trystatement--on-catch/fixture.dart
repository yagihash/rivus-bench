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
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__call() {
  p('fixture.dart:28:6 flow_thrown_param__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__generic() {
  p('fixture.dart:35:6 flow_thrown_param__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:42:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__file() {
  p('fixture.dart:58:6 flow_thrown_param__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__pkg() {
  p('fixture.dart:65:6 flow_thrown_param__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__closure() {
  p('fixture.dart:72:6 flow_thrown_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:75:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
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
    p('fixture.dart:98:7 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void flow_thrown_param__iface() {
  p('fixture.dart:114:6 flow_thrown_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:125:8 CtxBoxE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void flow_thrown_param__field() {
  p('fixture.dart:141:6 flow_thrown_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:150:11 ctxElemE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void flow_thrown_param__elem() {
  p('fixture.dart:165:6 flow_thrown_param__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:173:5 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_cond__call() {
  p('fixture.dart:188:6 flow_thrown_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_thrown_cond__generic() {
  p('fixture.dart:195:6 flow_thrown_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:202:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_cond__file() {
  p('fixture.dart:218:6 flow_thrown_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_thrown_cond__pkg() {
  p('fixture.dart:225:6 flow_thrown_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_thrown_cond__closure() {
  p('fixture.dart:232:6 flow_thrown_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:235:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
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
    p('fixture.dart:258:7 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void flow_thrown_cond__iface() {
  p('fixture.dart:274:6 flow_thrown_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:285:8 CtxBoxI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void flow_thrown_cond__field() {
  p('fixture.dart:301:6 flow_thrown_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:310:11 ctxElemI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void flow_thrown_cond__elem() {
  p('fixture.dart:325:6 flow_thrown_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:333:5 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:348:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:355:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:362:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:378:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:385:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:392:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:395:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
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
    p('fixture.dart:418:7 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:434:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:445:8 CtxBoxC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:461:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:470:11 ctxElemC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:485:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:494:7 CtxMixinE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_thrown_param__mixin() {
  p('fixture.dart:512:6 flow_thrown_param__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:521:7 CtxMixinI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_thrown_cond__mixin() {
  p('fixture.dart:539:6 flow_thrown_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:548:7 CtxMixinC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:566:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__call': flow_thrown_param__call, 'flow_thrown_param__generic': flow_thrown_param__generic, 'flow_thrown_param__file': flow_thrown_param__file, 'flow_thrown_param__pkg': flow_thrown_param__pkg, 'flow_thrown_param__closure': flow_thrown_param__closure, 'flow_thrown_param__iface': flow_thrown_param__iface, 'flow_thrown_param__field': flow_thrown_param__field, 'flow_thrown_param__elem': flow_thrown_param__elem, 'flow_thrown_cond__call': flow_thrown_cond__call, 'flow_thrown_cond__generic': flow_thrown_cond__generic, 'flow_thrown_cond__file': flow_thrown_cond__file, 'flow_thrown_cond__pkg': flow_thrown_cond__pkg, 'flow_thrown_cond__closure': flow_thrown_cond__closure, 'flow_thrown_cond__iface': flow_thrown_cond__iface, 'flow_thrown_cond__field': flow_thrown_cond__field, 'flow_thrown_cond__elem': flow_thrown_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_thrown_param__mixin': flow_thrown_param__mixin, 'flow_thrown_cond__mixin': flow_thrown_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
