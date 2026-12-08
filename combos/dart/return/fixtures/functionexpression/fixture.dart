import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:17:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void flow_capture_read__call() {
  p('fixture.dart:26:6 flow_capture_read__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_capture_read__generic() {
  p('fixture.dart:33:6 flow_capture_read__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:48:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void flow_capture_read__closure() {
  p('fixture.dart:57:6 flow_capture_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:60:17 func-lit');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:67:15 func-lit');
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
    p('fixture.dart:84:7 CtxImplE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:91:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
  }
}

void flow_capture_read__iface() {
  p('fixture.dart:101:6 flow_capture_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:112:8 CtxBoxE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:119:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    this.f = r + n;
  }
}

void flow_capture_read__field() {
  p('fixture.dart:129:6 flow_capture_read__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:138:11 ctxElemE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:145:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return <int>[r + n];
}

void flow_capture_read__elem() {
  p('fixture.dart:154:6 flow_capture_read__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:162:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:169:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:185:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:192:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:200:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

void ctrl_1__closure() {
  p('fixture.dart:209:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:212:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:219:15 func-lit');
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
    p('fixture.dart:236:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:243:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    return r + n;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:264:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:271:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    this.f = r + n;
  }
}

void ctrl_1__field() {
  p('fixture.dart:281:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:290:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:297:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return <int>[r + n];
}

void ctrl_1__elem() {
  p('fixture.dart:306:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_capture_read__call': flow_capture_read__call, 'flow_capture_read__generic': flow_capture_read__generic, 'flow_capture_read__closure': flow_capture_read__closure, 'flow_capture_read__iface': flow_capture_read__iface, 'flow_capture_read__field': flow_capture_read__field, 'flow_capture_read__elem': flow_capture_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
