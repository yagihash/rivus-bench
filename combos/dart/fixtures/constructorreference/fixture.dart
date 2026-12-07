import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field__call {
  final int n;
  Bxflow_tearoff_arg_field__call.named(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__call.named;
  final r = f(a).n;
  sink(r);
}

void flow_tearoff_arg_field__call() {
  p('fixture.dart:27:6 flow_tearoff_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_tearoff_arg_field__generic {
  final int n;
  Bxflow_tearoff_arg_field__generic.named(this.n);
}

void flow_tearoff_arg_field__generic() {
  p('fixture.dart:38:6 flow_tearoff_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__generic.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field__file {
  final int n;
  Bxflow_tearoff_arg_field__file.named(this.n);
}

void flow_tearoff_arg_field__file() {
  p('fixture.dart:59:6 flow_tearoff_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_tearoff_arg_field__pkg() {
  p('fixture.dart:65:6 flow_tearoff_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bxflow_tearoff_arg_field__closure {
  final int n;
  Bxflow_tearoff_arg_field__closure.named(this.n);
}

void flow_tearoff_arg_field__closure() {
  p('fixture.dart:76:6 flow_tearoff_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__closure.named;
    final r = f(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxflow_tearoff_arg_field__iface {
  final int n;
  Bxflow_tearoff_arg_field__iface.named(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:100:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__iface.named;
    final r = f(a).n;
    sink(r);
  }
}

void flow_tearoff_arg_field__iface() {
  p('fixture.dart:110:6 flow_tearoff_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_tearoff_arg_field__field {
  final int n;
  Bxflow_tearoff_arg_field__field.named(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_tearoff_arg_field__field() {
  p('fixture.dart:126:6 flow_tearoff_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__field.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field__elem {
  final int n;
  Bxflow_tearoff_arg_field__elem.named(this.n);
}

void flow_tearoff_arg_field__elem() {
  p('fixture.dart:144:6 flow_tearoff_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__elem.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__call {
  final int n;
  Bxctrl_1__call.named(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:161:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__call.named;
  final r = f(a).n;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:170:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  final int n;
  Bxctrl_1__generic.named(this.n);
}

void ctrl_1__generic() {
  p('fixture.dart:181:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:187:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__generic.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__file {
  final int n;
  Bxctrl_1__file.named(this.n);
}

void ctrl_1__file() {
  p('fixture.dart:202:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:208:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Bxctrl_1__closure {
  final int n;
  Bxctrl_1__closure.named(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__closure.named;
    final r = f(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  final int n;
  Bxctrl_1__iface.named(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:243:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__iface.named;
    final r = f(a).n;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  final int n;
  Bxctrl_1__field.named(this.n);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:269:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__field.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__elem {
  final int n;
  Bxctrl_1__elem.named(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:287:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__elem.named;
  final r = f(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field__call': flow_tearoff_arg_field__call, 'flow_tearoff_arg_field__generic': flow_tearoff_arg_field__generic, 'flow_tearoff_arg_field__file': flow_tearoff_arg_field__file, 'flow_tearoff_arg_field__pkg': flow_tearoff_arg_field__pkg, 'flow_tearoff_arg_field__closure': flow_tearoff_arg_field__closure, 'flow_tearoff_arg_field__iface': flow_tearoff_arg_field__iface, 'flow_tearoff_arg_field__field': flow_tearoff_arg_field__field, 'flow_tearoff_arg_field__elem': flow_tearoff_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
