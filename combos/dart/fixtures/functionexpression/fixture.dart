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
  sink(r + n);
}

void flow_capture_read__call() {
  p('fixture.dart:29:6 flow_capture_read__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_capture_read__generic() {
  p('fixture.dart:35:6 flow_capture_read__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:49:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void flow_capture_read__file() {
  p('fixture.dart:58:6 flow_capture_read__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_capture_read__pkg() {
  p('fixture.dart:64:6 flow_capture_read__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_capture_read__closure() {
  p('fixture.dart:70:6 flow_capture_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:80:15 func-lit');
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
    p('fixture.dart:96:8 CtxImplE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:103:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  }
}

void flow_capture_read__iface() {
  p('fixture.dart:113:6 flow_capture_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_capture_read__field() {
  p('fixture.dart:124:6 flow_capture_read__field');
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
    p('fixture.dart:135:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void flow_capture_read__elem() {
  p('fixture.dart:144:6 flow_capture_read__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:154:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:163:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:170:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctrl_1__call() {
  p('fixture.dart:179:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:185:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:191:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:199:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctrl_1__file() {
  p('fixture.dart:208:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:214:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:220:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:223:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:230:15 func-lit');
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
    p('fixture.dart:246:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:253:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:263:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:274:6 ctrl_1__field');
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
    p('fixture.dart:285:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctrl_1__elem() {
  p('fixture.dart:294:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:304:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_capture_read__call': flow_capture_read__call, 'flow_capture_read__generic': flow_capture_read__generic, 'flow_capture_read__file': flow_capture_read__file, 'flow_capture_read__pkg': flow_capture_read__pkg, 'flow_capture_read__closure': flow_capture_read__closure, 'flow_capture_read__iface': flow_capture_read__iface, 'flow_capture_read__field': flow_capture_read__field, 'flow_capture_read__elem': flow_capture_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
