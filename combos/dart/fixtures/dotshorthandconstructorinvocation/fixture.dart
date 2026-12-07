import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_new_arg_field__call {
  final int n;
  Dshflow_new_arg_field__call(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__call b = .new(a);
  sink(b.n);
}

void flow_new_arg_field__call() {
  p('fixture.dart:26:6 flow_new_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Dshflow_new_arg_field__generic {
  final int n;
  Dshflow_new_arg_field__generic(this.n);
}

void flow_new_arg_field__generic() {
  p('fixture.dart:37:6 flow_new_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__generic b = .new(a);
  sink(b.n);
}

class Dshflow_new_arg_field__file {
  final int n;
  Dshflow_new_arg_field__file(this.n);
}

void flow_new_arg_field__file() {
  p('fixture.dart:57:6 flow_new_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_new_arg_field__pkg() {
  p('fixture.dart:63:6 flow_new_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Dshflow_new_arg_field__closure {
  final int n;
  Dshflow_new_arg_field__closure(this.n);
}

void flow_new_arg_field__closure() {
  p('fixture.dart:74:6 flow_new_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_new_arg_field__closure b = .new(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshflow_new_arg_field__iface {
  final int n;
  Dshflow_new_arg_field__iface(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_new_arg_field__iface b = .new(a);
    sink(b.n);
  }
}

void flow_new_arg_field__iface() {
  p('fixture.dart:106:6 flow_new_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Dshflow_new_arg_field__field {
  final int n;
  Dshflow_new_arg_field__field(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_new_arg_field__field() {
  p('fixture.dart:122:6 flow_new_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__field b = .new(a);
  sink(b.n);
}

class Dshflow_new_arg_field__elem {
  final int n;
  Dshflow_new_arg_field__elem(this.n);
}

void flow_new_arg_field__elem() {
  p('fixture.dart:139:6 flow_new_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__elem b = .new(a);
  sink(b.n);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__call b = .new(a);
  sink(b.n);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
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
  final Dshctrl_1__generic b = .new(a);
  sink(b.n);
}

class Dshctrl_1__file {
  final int n;
  Dshctrl_1__file(this.n);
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

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__closure b = .new(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__iface b = .new(a);
    sink(b.n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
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
  final Dshctrl_1__field b = .new(a);
  sink(b.n);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__elem b = .new(a);
  sink(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_new_arg_field__call': flow_new_arg_field__call, 'flow_new_arg_field__generic': flow_new_arg_field__generic, 'flow_new_arg_field__file': flow_new_arg_field__file, 'flow_new_arg_field__pkg': flow_new_arg_field__pkg, 'flow_new_arg_field__closure': flow_new_arg_field__closure, 'flow_new_arg_field__iface': flow_new_arg_field__iface, 'flow_new_arg_field__field': flow_new_arg_field__field, 'flow_new_arg_field__elem': flow_new_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
