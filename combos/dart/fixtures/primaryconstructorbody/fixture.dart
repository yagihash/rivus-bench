import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Qbflow_body_init_field__call(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:16:3 Qbflow_body_init_field__call');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__call(a).y;
  sink(r);
}

void flow_body_init_field__call() {
  p('fixture.dart:29:6 flow_body_init_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Qbflow_body_init_field__generic(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:38:3 Qbflow_body_init_field__generic');
  }
}

void flow_body_init_field__generic() {
  p('fixture.dart:43:6 flow_body_init_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__generic(a).y;
  sink(r);
}

class Qbflow_body_init_field__file(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:61:3 Qbflow_body_init_field__file');
  }
}

void flow_body_init_field__file() {
  p('fixture.dart:66:6 flow_body_init_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_body_init_field__pkg() {
  p('fixture.dart:72:6 flow_body_init_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Qbflow_body_init_field__closure(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:81:3 Qbflow_body_init_field__closure');
  }
}

void flow_body_init_field__closure() {
  p('fixture.dart:86:6 flow_body_init_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:89:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__closure(a).y;
    sink(r);
  };
  ctxCl();
}

class Qbflow_body_init_field__iface(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:102:3 Qbflow_body_init_field__iface');
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:112:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__iface(a).y;
    sink(r);
  }
}

void flow_body_init_field__iface() {
  p('fixture.dart:121:6 flow_body_init_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Qbflow_body_init_field__field(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:131:3 Qbflow_body_init_field__field');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_body_init_field__field() {
  p('fixture.dart:140:6 flow_body_init_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__field(a).y;
  sink(r);
}

class Qbflow_body_init_field__elem(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:155:3 Qbflow_body_init_field__elem');
  }
}

void flow_body_init_field__elem() {
  p('fixture.dart:160:6 flow_body_init_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__elem(a).y;
  sink(r);
}

class Qbctrl_1__call(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:174:3 Qbctrl_1__call');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:179:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__call(a).y;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:187:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Qbctrl_1__generic(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:196:3 Qbctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:201:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:207:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__generic(a).y;
  sink(r);
}

class Qbctrl_1__file(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:219:3 Qbctrl_1__file');
  }
}

void ctrl_1__file() {
  p('fixture.dart:224:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:230:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Qbctrl_1__closure(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:239:3 Qbctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:244:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:247:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__closure(a).y;
    sink(r);
  };
  ctxCl();
}

class Qbctrl_1__iface(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:260:3 Qbctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:270:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__iface(a).y;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:279:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Qbctrl_1__field(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:289:3 Qbctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:298:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__field(a).y;
  sink(r);
}

class Qbctrl_1__elem(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:313:3 Qbctrl_1__elem');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:318:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__elem(a).y;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_init_field__call': flow_body_init_field__call, 'flow_body_init_field__generic': flow_body_init_field__generic, 'flow_body_init_field__file': flow_body_init_field__file, 'flow_body_init_field__pkg': flow_body_init_field__pkg, 'flow_body_init_field__closure': flow_body_init_field__closure, 'flow_body_init_field__iface': flow_body_init_field__iface, 'flow_body_init_field__field': flow_body_init_field__field, 'flow_body_init_field__elem': flow_body_init_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
