import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_implicit_arg_field__call {
  final int n;
  Bxflow_implicit_arg_field__call(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__call(a).n;
  sink(r);
}

void flow_implicit_arg_field__call() {
  p('fixture.dart:26:6 flow_implicit_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_implicit_arg_field__generic {
  final int n;
  Bxflow_implicit_arg_field__generic(this.n);
}

void flow_implicit_arg_field__generic() {
  p('fixture.dart:37:6 flow_implicit_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__generic(a).n;
  sink(r);
}

class Bxflow_implicit_arg_field__file {
  final int n;
  Bxflow_implicit_arg_field__file(this.n);
}

void flow_implicit_arg_field__file() {
  p('fixture.dart:57:6 flow_implicit_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_implicit_arg_field__pkg() {
  p('fixture.dart:63:6 flow_implicit_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bxflow_implicit_arg_field__closure {
  final int n;
  Bxflow_implicit_arg_field__closure(this.n);
}

void flow_implicit_arg_field__closure() {
  p('fixture.dart:74:6 flow_implicit_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxflow_implicit_arg_field__iface {
  final int n;
  Bxflow_implicit_arg_field__iface(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__iface(a).n;
    sink(r);
  }
}

void flow_implicit_arg_field__iface() {
  p('fixture.dart:106:6 flow_implicit_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_implicit_arg_field__field {
  final int n;
  Bxflow_implicit_arg_field__field(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_implicit_arg_field__field() {
  p('fixture.dart:122:6 flow_implicit_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__field(a).n;
  sink(r);
}

class Bxflow_implicit_arg_field__elem {
  final int n;
  Bxflow_implicit_arg_field__elem(this.n);
}

void flow_implicit_arg_field__elem() {
  p('fixture.dart:139:6 flow_implicit_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__elem(a).n;
  sink(r);
}

class Bxctrl_1__call {
  final int n;
  Bxctrl_1__call(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__call(a).n;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  final int n;
  Bxctrl_1__generic(this.n);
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
  final r = Bxctrl_1__generic(a).n;
  sink(r);
}

class Bxctrl_1__file {
  final int n;
  Bxctrl_1__file(this.n);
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

class Bxctrl_1__closure {
  final int n;
  Bxctrl_1__closure(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  final int n;
  Bxctrl_1__iface(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__iface(a).n;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  final int n;
  Bxctrl_1__field(this.n);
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
  final r = Bxctrl_1__field(a).n;
  sink(r);
}

class Bxctrl_1__elem {
  final int n;
  Bxctrl_1__elem(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__elem(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_arg_field__call': flow_implicit_arg_field__call, 'flow_implicit_arg_field__generic': flow_implicit_arg_field__generic, 'flow_implicit_arg_field__file': flow_implicit_arg_field__file, 'flow_implicit_arg_field__pkg': flow_implicit_arg_field__pkg, 'flow_implicit_arg_field__closure': flow_implicit_arg_field__closure, 'flow_implicit_arg_field__iface': flow_implicit_arg_field__iface, 'flow_implicit_arg_field__field': flow_implicit_arg_field__field, 'flow_implicit_arg_field__elem': flow_implicit_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
