import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Baseflow_super_arg_field__call {
  final int a;
  final int b;
  Baseflow_super_arg_field__call(this.a, this.b);
}

class Derivedflow_super_arg_field__call extends Baseflow_super_arg_field__call {
  Derivedflow_super_arg_field__call(super.a, super.b);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__call(a, 0).a;
  sink(r);
}

void flow_super_arg_field__call() {
  p('fixture.dart:28:6 flow_super_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Baseflow_super_arg_field__generic {
  final int a;
  final int b;
  Baseflow_super_arg_field__generic(this.a, this.b);
}

class Derivedflow_super_arg_field__generic extends Baseflow_super_arg_field__generic {
  Derivedflow_super_arg_field__generic(super.a, super.b);
}

void flow_super_arg_field__generic() {
  p('fixture.dart:44:6 flow_super_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__generic(a, 0).a;
  sink(r);
}

class Baseflow_super_arg_field__closure {
  final int a;
  final int b;
  Baseflow_super_arg_field__closure(this.a, this.b);
}

class Derivedflow_super_arg_field__closure extends Baseflow_super_arg_field__closure {
  Derivedflow_super_arg_field__closure(super.a, super.b);
}

void flow_super_arg_field__closure() {
  p('fixture.dart:69:6 flow_super_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__closure(a, 0).a;
    sink(r);
  };
  ctxCl();
}

class Baseflow_super_arg_field__iface {
  final int a;
  final int b;
  Baseflow_super_arg_field__iface(this.a, this.b);
}

class Derivedflow_super_arg_field__iface extends Baseflow_super_arg_field__iface {
  Derivedflow_super_arg_field__iface(super.a, super.b);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__iface(a, 0).a;
    sink(r);
  }
}

void flow_super_arg_field__iface() {
  p('fixture.dart:106:6 flow_super_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Baseflow_super_arg_field__field {
  final int a;
  final int b;
  Baseflow_super_arg_field__field(this.a, this.b);
}

class Derivedflow_super_arg_field__field extends Baseflow_super_arg_field__field {
  Derivedflow_super_arg_field__field(super.a, super.b);
}

class CtxBoxE {
  int f = 0;
}

void flow_super_arg_field__field() {
  p('fixture.dart:127:6 flow_super_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__field(a, 0).a;
  sink(r);
}

class Baseflow_super_arg_field__elem {
  final int a;
  final int b;
  Baseflow_super_arg_field__elem(this.a, this.b);
}

class Derivedflow_super_arg_field__elem extends Baseflow_super_arg_field__elem {
  Derivedflow_super_arg_field__elem(super.a, super.b);
}

void flow_super_arg_field__elem() {
  p('fixture.dart:149:6 flow_super_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__elem(a, 0).a;
  sink(r);
}

class Basectrl_1__call {
  final int a;
  final int b;
  Basectrl_1__call(this.a, this.b);
}

class Derivedctrl_1__call extends Basectrl_1__call {
  Derivedctrl_1__call(super.a, super.b);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:170:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__call(a, 0).a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Basectrl_1__generic {
  final int a;
  final int b;
  Basectrl_1__generic(this.a, this.b);
}

class Derivedctrl_1__generic extends Basectrl_1__generic {
  Derivedctrl_1__generic(super.a, super.b);
}

void ctrl_1__generic() {
  p('fixture.dart:194:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:200:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__generic(a, 0).a;
  sink(r);
}

class Basectrl_1__closure {
  final int a;
  final int b;
  Basectrl_1__closure(this.a, this.b);
}

class Derivedctrl_1__closure extends Basectrl_1__closure {
  Derivedctrl_1__closure(super.a, super.b);
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__closure(a, 0).a;
    sink(r);
  };
  ctxCl();
}

class Basectrl_1__iface {
  final int a;
  final int b;
  Basectrl_1__iface(this.a, this.b);
}

class Derivedctrl_1__iface extends Basectrl_1__iface {
  Derivedctrl_1__iface(super.a, super.b);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:247:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__iface(a, 0).a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:256:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Basectrl_1__field {
  final int a;
  final int b;
  Basectrl_1__field(this.a, this.b);
}

class Derivedctrl_1__field extends Basectrl_1__field {
  Derivedctrl_1__field(super.a, super.b);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:277:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__field(a, 0).a;
  sink(r);
}

class Basectrl_1__elem {
  final int a;
  final int b;
  Basectrl_1__elem(this.a, this.b);
}

class Derivedctrl_1__elem extends Basectrl_1__elem {
  Derivedctrl_1__elem(super.a, super.b);
}

void ctrl_1__elem() {
  p('fixture.dart:299:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__elem(a, 0).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field__call': flow_super_arg_field__call, 'flow_super_arg_field__generic': flow_super_arg_field__generic, 'flow_super_arg_field__closure': flow_super_arg_field__closure, 'flow_super_arg_field__iface': flow_super_arg_field__iface, 'flow_super_arg_field__field': flow_super_arg_field__field, 'flow_super_arg_field__elem': flow_super_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
