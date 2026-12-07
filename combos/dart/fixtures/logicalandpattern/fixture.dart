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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void flow_andpat_then__call() {
  p('fixture.dart:24:6 flow_andpat_then__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_andpat_then__generic() {
  p('fixture.dart:30:6 flow_andpat_then__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:6 ctxGenE');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void flow_andpat_then__file() {
  p('fixture.dart:48:6 flow_andpat_then__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_andpat_then__pkg() {
  p('fixture.dart:54:6 flow_andpat_then__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_andpat_then__closure() {
  p('fixture.dart:60:6 flow_andpat_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:81:8 CtxImplE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sink(r);
  }
}

void flow_andpat_then__iface() {
  p('fixture.dart:93:6 flow_andpat_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_andpat_then__field() {
  p('fixture.dart:104:6 flow_andpat_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void flow_andpat_then__elem() {
  p('fixture.dart:119:6 flow_andpat_then__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:133:6 ctxCallI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_decide__call() {
  p('fixture.dart:144:6 flow_andpat_decide__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_andpat_decide__generic() {
  p('fixture.dart:150:6 flow_andpat_decide__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:156:6 ctxGenI');
  final int ctxSrc = ctxP;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_decide__file() {
  p('fixture.dart:168:6 flow_andpat_decide__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_andpat_decide__pkg() {
  p('fixture.dart:174:6 flow_andpat_decide__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_andpat_decide__closure() {
  p('fixture.dart:180:6 flow_andpat_decide__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:183:17 func-lit');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:201:8 CtxImplI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

void flow_andpat_decide__iface() {
  p('fixture.dart:213:6 flow_andpat_decide__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_andpat_decide__field() {
  p('fixture.dart:224:6 flow_andpat_decide__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_decide__elem() {
  p('fixture.dart:239:6 flow_andpat_decide__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:253:6 ctxCallC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:264:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:270:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:276:6 ctxGenC');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:288:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:294:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:300:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:303:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:321:8 CtxImplC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:333:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:344:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:359:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_andpat_then__call': flow_andpat_then__call, 'flow_andpat_then__generic': flow_andpat_then__generic, 'flow_andpat_then__file': flow_andpat_then__file, 'flow_andpat_then__pkg': flow_andpat_then__pkg, 'flow_andpat_then__closure': flow_andpat_then__closure, 'flow_andpat_then__iface': flow_andpat_then__iface, 'flow_andpat_then__field': flow_andpat_then__field, 'flow_andpat_then__elem': flow_andpat_then__elem, 'flow_andpat_decide__call': flow_andpat_decide__call, 'flow_andpat_decide__generic': flow_andpat_decide__generic, 'flow_andpat_decide__file': flow_andpat_decide__file, 'flow_andpat_decide__pkg': flow_andpat_decide__pkg, 'flow_andpat_decide__closure': flow_andpat_decide__closure, 'flow_andpat_decide__iface': flow_andpat_decide__iface, 'flow_andpat_decide__field': flow_andpat_decide__field, 'flow_andpat_decide__elem': flow_andpat_decide__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
