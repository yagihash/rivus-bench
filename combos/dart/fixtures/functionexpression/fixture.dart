import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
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
  sink(r + n);
}

void flow_capture_read__call() {
  p('fixture.dart:26:6 flow_capture_read__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_capture_read__generic() {
  p('fixture.dart:32:6 flow_capture_read__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:46:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void flow_capture_read__closure() {
  p('fixture.dart:55:6 flow_capture_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:58:17 func-lit');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:65:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:81:8 CtxImplE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:88:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  }
}

void flow_capture_read__iface() {
  p('fixture.dart:98:6 flow_capture_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_capture_read__field() {
  p('fixture.dart:109:6 flow_capture_read__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:120:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void flow_capture_read__elem() {
  p('fixture.dart:129:6 flow_capture_read__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:139:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:148:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:155:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:170:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:176:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:184:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctrl_1__closure() {
  p('fixture.dart:193:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:196:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:203:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:219:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:226:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:236:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:247:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:258:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctrl_1__elem() {
  p('fixture.dart:267:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:277:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_capture_read__call': flow_capture_read__call, 'flow_capture_read__generic': flow_capture_read__generic, 'flow_capture_read__closure': flow_capture_read__closure, 'flow_capture_read__iface': flow_capture_read__iface, 'flow_capture_read__field': flow_capture_read__field, 'flow_capture_read__elem': flow_capture_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
