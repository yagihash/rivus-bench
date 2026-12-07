import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Csflow_const_arg__call {
  final int n;
  const Csflow_const_arg__call(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__call(-5).n + a;
  sink(r);
}

void flow_const_arg__call() {
  p('fixture.dart:26:6 flow_const_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Csflow_const_arg__generic {
  final int n;
  const Csflow_const_arg__generic(this.n);
}

void flow_const_arg__generic() {
  p('fixture.dart:37:6 flow_const_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__generic(-5).n + a;
  sink(r);
}

class Csflow_const_arg__file {
  final int n;
  const Csflow_const_arg__file(this.n);
}

void flow_const_arg__file() {
  p('fixture.dart:57:6 flow_const_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_const_arg__pkg() {
  p('fixture.dart:63:6 flow_const_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Csflow_const_arg__closure {
  final int n;
  const Csflow_const_arg__closure(this.n);
}

void flow_const_arg__closure() {
  p('fixture.dart:74:6 flow_const_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__closure(-5).n + a;
    sink(r);
  };
  ctxCl();
}

class Csflow_const_arg__iface {
  final int n;
  const Csflow_const_arg__iface(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__iface(-5).n + a;
    sink(r);
  }
}

void flow_const_arg__iface() {
  p('fixture.dart:106:6 flow_const_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Csflow_const_arg__field {
  final int n;
  const Csflow_const_arg__field(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_const_arg__field() {
  p('fixture.dart:122:6 flow_const_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__field(-5).n + a;
  sink(r);
}

class Csflow_const_arg__elem {
  final int n;
  const Csflow_const_arg__elem(this.n);
}

void flow_const_arg__elem() {
  p('fixture.dart:139:6 flow_const_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__elem(-5).n + a;
  sink(r);
}

class Csctrl_1__call {
  final int n;
  const Csctrl_1__call(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__call(-5).n + a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Csctrl_1__generic {
  final int n;
  const Csctrl_1__generic(this.n);
}

void ctrl_1__generic() {
  p('fixture.dart:174:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:180:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__generic(-5).n + a;
  sink(r);
}

class Csctrl_1__file {
  final int n;
  const Csctrl_1__file(this.n);
}

void ctrl_1__file() {
  p('fixture.dart:194:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:200:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Csctrl_1__closure {
  final int n;
  const Csctrl_1__closure(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__closure(-5).n + a;
    sink(r);
  };
  ctxCl();
}

class Csctrl_1__iface {
  final int n;
  const Csctrl_1__iface(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__iface(-5).n + a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Csctrl_1__field {
  final int n;
  const Csctrl_1__field(this.n);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__field(-5).n + a;
  sink(r);
}

class Csctrl_1__elem {
  final int n;
  const Csctrl_1__elem(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__elem(-5).n + a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg__call': flow_const_arg__call, 'flow_const_arg__generic': flow_const_arg__generic, 'flow_const_arg__file': flow_const_arg__file, 'flow_const_arg__pkg': flow_const_arg__pkg, 'flow_const_arg__closure': flow_const_arg__closure, 'flow_const_arg__iface': flow_const_arg__iface, 'flow_const_arg__field': flow_const_arg__field, 'flow_const_arg__elem': flow_const_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
