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
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__call() {
  p('fixture.dart:25:6 flow_thrown_param__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__generic() {
  p('fixture.dart:32:6 flow_thrown_param__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__file() {
  p('fixture.dart:52:6 flow_thrown_param__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__pkg() {
  p('fixture.dart:59:6 flow_thrown_param__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__closure() {
  p('fixture.dart:66:6 flow_thrown_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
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
    p('fixture.dart:89:7 CtxImplE.run');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void flow_thrown_param__iface() {
  p('fixture.dart:102:6 flow_thrown_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:113:8 CtxBoxE.run');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void flow_thrown_param__field() {
  p('fixture.dart:126:6 flow_thrown_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:135:11 ctxElemE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void flow_thrown_param__elem() {
  p('fixture.dart:147:6 flow_thrown_param__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:155:5 ctxCallC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:167:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:174:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:181:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:194:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:201:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:208:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:211:17 func-lit');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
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
    p('fixture.dart:231:7 CtxImplC.run');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:244:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:255:8 CtxBoxC.run');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:268:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:277:11 ctxElemC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:289:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:298:7 CtxMixinE.run');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_thrown_param__mixin() {
  p('fixture.dart:313:6 flow_thrown_param__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:322:7 CtxMixinC.run');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:337:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__call': flow_thrown_param__call, 'flow_thrown_param__generic': flow_thrown_param__generic, 'flow_thrown_param__file': flow_thrown_param__file, 'flow_thrown_param__pkg': flow_thrown_param__pkg, 'flow_thrown_param__closure': flow_thrown_param__closure, 'flow_thrown_param__iface': flow_thrown_param__iface, 'flow_thrown_param__field': flow_thrown_param__field, 'flow_thrown_param__elem': flow_thrown_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_thrown_param__mixin': flow_thrown_param__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
