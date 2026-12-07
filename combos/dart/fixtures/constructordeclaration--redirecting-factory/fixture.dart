import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dotflow_redirect_arg_field__call {
  final int n;

  factory Dotflow_redirect_arg_field__call(int n) = Dotflow_redirect_arg_field__call._;

  Dotflow_redirect_arg_field__call._(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__call(a).n;
  sink(r);
}

void flow_redirect_arg_field__call() {
  p('fixture.dart:26:6 flow_redirect_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Dotflow_redirect_arg_field__generic {
  final int n;

  factory Dotflow_redirect_arg_field__generic(int n) = Dotflow_redirect_arg_field__generic._;

  Dotflow_redirect_arg_field__generic._(this.n);
}

void flow_redirect_arg_field__generic() {
  p('fixture.dart:40:6 flow_redirect_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__generic(a).n;
  sink(r);
}

class Dotflow_redirect_arg_field__closure {
  final int n;

  factory Dotflow_redirect_arg_field__closure(int n) = Dotflow_redirect_arg_field__closure._;

  Dotflow_redirect_arg_field__closure._(this.n);
}

void flow_redirect_arg_field__closure() {
  p('fixture.dart:63:6 flow_redirect_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:66:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Dotflow_redirect_arg_field__iface {
  final int n;

  factory Dotflow_redirect_arg_field__iface(int n) = Dotflow_redirect_arg_field__iface._;

  Dotflow_redirect_arg_field__iface._(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:89:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__iface(a).n;
    sink(r);
  }
}

void flow_redirect_arg_field__iface() {
  p('fixture.dart:98:6 flow_redirect_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Dotflow_redirect_arg_field__field {
  final int n;

  factory Dotflow_redirect_arg_field__field(int n) = Dotflow_redirect_arg_field__field._;

  Dotflow_redirect_arg_field__field._(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_redirect_arg_field__field() {
  p('fixture.dart:117:6 flow_redirect_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__field(a).n;
  sink(r);
}

class Dotflow_redirect_arg_field__elem {
  final int n;

  factory Dotflow_redirect_arg_field__elem(int n) = Dotflow_redirect_arg_field__elem._;

  Dotflow_redirect_arg_field__elem._(this.n);
}

void flow_redirect_arg_field__elem() {
  p('fixture.dart:137:6 flow_redirect_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__elem(a).n;
  sink(r);
}

class Dotctrl_1__call {
  final int n;

  factory Dotctrl_1__call(int n) = Dotctrl_1__call._;

  Dotctrl_1__call._(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:156:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__call(a).n;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Dotctrl_1__generic {
  final int n;

  factory Dotctrl_1__generic(int n) = Dotctrl_1__generic._;

  Dotctrl_1__generic._(this.n);
}

void ctrl_1__generic() {
  p('fixture.dart:178:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:184:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__generic(a).n;
  sink(r);
}

class Dotctrl_1__closure {
  final int n;

  factory Dotctrl_1__closure(int n) = Dotctrl_1__closure._;

  Dotctrl_1__closure._(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:201:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:204:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Dotctrl_1__iface {
  final int n;

  factory Dotctrl_1__iface(int n) = Dotctrl_1__iface._;

  Dotctrl_1__iface._(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:227:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__iface(a).n;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:236:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Dotctrl_1__field {
  final int n;

  factory Dotctrl_1__field(int n) = Dotctrl_1__field._;

  Dotctrl_1__field._(this.n);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:255:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__field(a).n;
  sink(r);
}

class Dotctrl_1__elem {
  final int n;

  factory Dotctrl_1__elem(int n) = Dotctrl_1__elem._;

  Dotctrl_1__elem._(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:275:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__elem(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__call': flow_redirect_arg_field__call, 'flow_redirect_arg_field__generic': flow_redirect_arg_field__generic, 'flow_redirect_arg_field__closure': flow_redirect_arg_field__closure, 'flow_redirect_arg_field__iface': flow_redirect_arg_field__iface, 'flow_redirect_arg_field__field': flow_redirect_arg_field__field, 'flow_redirect_arg_field__elem': flow_redirect_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
