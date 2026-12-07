import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fiflow_init_arg_field__call {
  final int b;
  Fiflow_init_arg_field__call(int v) : this.b = v;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__call(a).b;
  sink(r);
}

void flow_init_arg_field__call() {
  p('fixture.dart:26:6 flow_init_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fiflow_init_arg_field__generic {
  final int b;
  Fiflow_init_arg_field__generic(int v) : this.b = v;
}

void flow_init_arg_field__generic() {
  p('fixture.dart:37:6 flow_init_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__generic(a).b;
  sink(r);
}

class Fiflow_init_arg_field__file {
  final int b;
  Fiflow_init_arg_field__file(int v) : this.b = v;
}

void flow_init_arg_field__file() {
  p('fixture.dart:57:6 flow_init_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_init_arg_field__pkg() {
  p('fixture.dart:63:6 flow_init_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fiflow_init_arg_field__closure {
  final int b;
  Fiflow_init_arg_field__closure(int v) : this.b = v;
}

void flow_init_arg_field__closure() {
  p('fixture.dart:74:6 flow_init_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Fiflow_init_arg_field__iface {
  final int b;
  Fiflow_init_arg_field__iface(int v) : this.b = v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__iface(a).b;
    sink(r);
  }
}

void flow_init_arg_field__iface() {
  p('fixture.dart:106:6 flow_init_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fiflow_init_arg_field__field {
  final int b;
  Fiflow_init_arg_field__field(int v) : this.b = v;
}

class CtxBoxE {
  int f = 0;
}

void flow_init_arg_field__field() {
  p('fixture.dart:122:6 flow_init_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__field(a).b;
  sink(r);
}

class Fiflow_init_arg_field__elem {
  final int b;
  Fiflow_init_arg_field__elem(int v) : this.b = v;
}

void flow_init_arg_field__elem() {
  p('fixture.dart:139:6 flow_init_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__elem(a).b;
  sink(r);
}

class Fictrl_1__call {
  final int b;
  Fictrl_1__call(int v) : this.b = v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__call(a).b;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fictrl_1__generic {
  final int b;
  Fictrl_1__generic(int v) : this.b = v;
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
  final r = Fictrl_1__generic(a).b;
  sink(r);
}

class Fictrl_1__file {
  final int b;
  Fictrl_1__file(int v) : this.b = v;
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

class Fictrl_1__closure {
  final int b;
  Fictrl_1__closure(int v) : this.b = v;
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Fictrl_1__iface {
  final int b;
  Fictrl_1__iface(int v) : this.b = v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__iface(a).b;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fictrl_1__field {
  final int b;
  Fictrl_1__field(int v) : this.b = v;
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
  final r = Fictrl_1__field(a).b;
  sink(r);
}

class Fictrl_1__elem {
  final int b;
  Fictrl_1__elem(int v) : this.b = v;
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__elem(a).b;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field__call': flow_init_arg_field__call, 'flow_init_arg_field__generic': flow_init_arg_field__generic, 'flow_init_arg_field__file': flow_init_arg_field__file, 'flow_init_arg_field__pkg': flow_init_arg_field__pkg, 'flow_init_arg_field__closure': flow_init_arg_field__closure, 'flow_init_arg_field__iface': flow_init_arg_field__iface, 'flow_init_arg_field__field': flow_init_arg_field__field, 'flow_init_arg_field__elem': flow_init_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
