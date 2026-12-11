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
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  return x;
}

void flow_catch_param_value__call() {
  p('fixture.dart:25:6 flow_catch_param_value__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_catch_param_value__generic() {
  p('fixture.dart:32:6 flow_catch_param_value__generic');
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
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  return x;
}

void flow_catch_param_value__file() {
  p('fixture.dart:52:6 flow_catch_param_value__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_catch_param_value__pkg() {
  p('fixture.dart:59:6 flow_catch_param_value__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_catch_param_value__closure() {
  p('fixture.dart:66:6 flow_catch_param_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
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
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    return x;
  }
}

void flow_catch_param_value__iface() {
  p('fixture.dart:102:6 flow_catch_param_value__iface');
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
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    this.f = x;
  }
}

void flow_catch_param_value__field() {
  p('fixture.dart:126:6 flow_catch_param_value__field');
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
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  return <int>[x];
}

void flow_catch_param_value__elem() {
  p('fixture.dart:147:6 flow_catch_param_value__elem');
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
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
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
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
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
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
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
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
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
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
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
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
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
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_catch_param_value__mixin() {
  p('fixture.dart:313:6 flow_catch_param_value__mixin');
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
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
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

final Map<String, dynamic Function()> flowVariants = {'flow_catch_param_value__call': flow_catch_param_value__call, 'flow_catch_param_value__generic': flow_catch_param_value__generic, 'flow_catch_param_value__file': flow_catch_param_value__file, 'flow_catch_param_value__pkg': flow_catch_param_value__pkg, 'flow_catch_param_value__closure': flow_catch_param_value__closure, 'flow_catch_param_value__iface': flow_catch_param_value__iface, 'flow_catch_param_value__field': flow_catch_param_value__field, 'flow_catch_param_value__elem': flow_catch_param_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_catch_param_value__mixin': flow_catch_param_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
