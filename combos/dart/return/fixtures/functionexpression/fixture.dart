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
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:20:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void flow_capture_read__call() {
  p('fixture.dart:29:6 flow_capture_read__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_capture_read__generic() {
  p('fixture.dart:36:6 flow_capture_read__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:51:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void flow_capture_read__file() {
  p('fixture.dart:60:6 flow_capture_read__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_capture_read__pkg() {
  p('fixture.dart:67:6 flow_capture_read__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_capture_read__closure() {
  p('fixture.dart:74:6 flow_capture_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:84:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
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
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:108:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
  }
}

void flow_capture_read__iface() {
  p('fixture.dart:118:6 flow_capture_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:129:8 CtxBoxE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:136:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    this.f = r + n;
  }
}

void flow_capture_read__field() {
  p('fixture.dart:146:6 flow_capture_read__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:162:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return <int>[r + n];
}

void flow_capture_read__elem() {
  p('fixture.dart:171:6 flow_capture_read__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:179:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:186:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void ctrl_1__call() {
  p('fixture.dart:195:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:202:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:209:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:217:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void ctrl_1__file() {
  p('fixture.dart:226:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:233:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:240:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:243:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:250:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:267:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:274:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:284:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:295:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:302:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    this.f = r + n;
  }
}

void ctrl_1__field() {
  p('fixture.dart:312:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:321:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:328:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return <int>[r + n];
}

void ctrl_1__elem() {
  p('fixture.dart:337:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:346:7 CtxMixinE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:353:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
  }
}

class CtxHostE with CtxMixinE {}

void flow_capture_read__mixin() {
  p('fixture.dart:365:6 flow_capture_read__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:374:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:381:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:393:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_capture_read__call': flow_capture_read__call, 'flow_capture_read__generic': flow_capture_read__generic, 'flow_capture_read__file': flow_capture_read__file, 'flow_capture_read__pkg': flow_capture_read__pkg, 'flow_capture_read__closure': flow_capture_read__closure, 'flow_capture_read__iface': flow_capture_read__iface, 'flow_capture_read__field': flow_capture_read__field, 'flow_capture_read__elem': flow_capture_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_capture_read__mixin': flow_capture_read__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
