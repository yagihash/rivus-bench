import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_call__call {
  final int n;
  Dshflow_static_call__call(this.n);
  static Dshflow_static_call__call make(int n) {
    p('fixture.dart:16:36 Dshflow_static_call__call.make');
    final r = Dshflow_static_call__call(n);
    return r;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:23:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__call b = .make(a);
  sink(b.n);
}

void flow_static_call__call() {
  p('fixture.dart:31:6 flow_static_call__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Dshflow_static_call__generic {
  final int n;
  Dshflow_static_call__generic(this.n);
  static Dshflow_static_call__generic make(int n) {
    p('fixture.dart:40:39 Dshflow_static_call__generic.make');
    final r = Dshflow_static_call__generic(n);
    return r;
  }
}

void flow_static_call__generic() {
  p('fixture.dart:47:6 flow_static_call__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__generic b = .make(a);
  sink(b.n);
}

class Dshflow_static_call__file {
  final int n;
  Dshflow_static_call__file(this.n);
  static Dshflow_static_call__file make(int n) {
    p('fixture.dart:65:36 Dshflow_static_call__file.make');
    final r = Dshflow_static_call__file(n);
    return r;
  }
}

void flow_static_call__file() {
  p('fixture.dart:72:6 flow_static_call__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_static_call__pkg() {
  p('fixture.dart:78:6 flow_static_call__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Dshflow_static_call__closure {
  final int n;
  Dshflow_static_call__closure(this.n);
  static Dshflow_static_call__closure make(int n) {
    p('fixture.dart:87:39 Dshflow_static_call__closure.make');
    final r = Dshflow_static_call__closure(n);
    return r;
  }
}

void flow_static_call__closure() {
  p('fixture.dart:94:6 flow_static_call__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__closure b = .make(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshflow_static_call__iface {
  final int n;
  Dshflow_static_call__iface(this.n);
  static Dshflow_static_call__iface make(int n) {
    p('fixture.dart:110:37 Dshflow_static_call__iface.make');
    final r = Dshflow_static_call__iface(n);
    return r;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:122:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__iface b = .make(a);
    sink(b.n);
  }
}

void flow_static_call__iface() {
  p('fixture.dart:131:6 flow_static_call__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Dshflow_static_call__field {
  final int n;
  Dshflow_static_call__field(this.n);
  static Dshflow_static_call__field make(int n) {
    p('fixture.dart:141:37 Dshflow_static_call__field.make');
    final r = Dshflow_static_call__field(n);
    return r;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_static_call__field() {
  p('fixture.dart:152:6 flow_static_call__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__field b = .make(a);
  sink(b.n);
}

class Dshflow_static_call__elem {
  final int n;
  Dshflow_static_call__elem(this.n);
  static Dshflow_static_call__elem make(int n) {
    p('fixture.dart:167:36 Dshflow_static_call__elem.make');
    final r = Dshflow_static_call__elem(n);
    return r;
  }
}

void flow_static_call__elem() {
  p('fixture.dart:174:6 flow_static_call__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__elem b = .make(a);
  sink(b.n);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
  static Dshctrl_1__call make(int n) {
    p('fixture.dart:188:26 Dshctrl_1__call.make');
    final r = Dshctrl_1__call(n);
    return r;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:195:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__call b = .make(a);
  sink(b.n);
}

void ctrl_1__call() {
  p('fixture.dart:203:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
  static Dshctrl_1__generic make(int n) {
    p('fixture.dart:212:29 Dshctrl_1__generic.make');
    final r = Dshctrl_1__generic(n);
    return r;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:219:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:225:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__generic b = .make(a);
  sink(b.n);
}

class Dshctrl_1__file {
  final int n;
  Dshctrl_1__file(this.n);
  static Dshctrl_1__file make(int n) {
    p('fixture.dart:237:26 Dshctrl_1__file.make');
    final r = Dshctrl_1__file(n);
    return r;
  }
}

void ctrl_1__file() {
  p('fixture.dart:244:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:250:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure make(int n) {
    p('fixture.dart:259:29 Dshctrl_1__closure.make');
    final r = Dshctrl_1__closure(n);
    return r;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:266:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:269:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__closure b = .make(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
  static Dshctrl_1__iface make(int n) {
    p('fixture.dart:282:27 Dshctrl_1__iface.make');
    final r = Dshctrl_1__iface(n);
    return r;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:294:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__iface b = .make(a);
    sink(b.n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
  static Dshctrl_1__field make(int n) {
    p('fixture.dart:313:27 Dshctrl_1__field.make');
    final r = Dshctrl_1__field(n);
    return r;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:324:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__field b = .make(a);
  sink(b.n);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
  static Dshctrl_1__elem make(int n) {
    p('fixture.dart:339:26 Dshctrl_1__elem.make');
    final r = Dshctrl_1__elem(n);
    return r;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:346:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__elem b = .make(a);
  sink(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__call': flow_static_call__call, 'flow_static_call__generic': flow_static_call__generic, 'flow_static_call__file': flow_static_call__file, 'flow_static_call__pkg': flow_static_call__pkg, 'flow_static_call__closure': flow_static_call__closure, 'flow_static_call__iface': flow_static_call__iface, 'flow_static_call__field': flow_static_call__field, 'flow_static_call__elem': flow_static_call__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
