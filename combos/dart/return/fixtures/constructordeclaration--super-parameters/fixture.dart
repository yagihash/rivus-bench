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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:20:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__call(a, 0).a;
  return r;
}

void flow_super_arg_field__call() {
  p('fixture.dart:28:6 flow_super_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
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
  p('fixture.dart:45:6 flow_super_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__generic(a, 0).a;
  return r;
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
  p('fixture.dart:71:6 flow_super_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:74:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__closure(a, 0).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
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
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:100:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__iface(a, 0).a;
    return r;
  }
}

void flow_super_arg_field__iface() {
  p('fixture.dart:109:6 flow_super_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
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

  void run(int ctxSrc) {
    p('fixture.dart:130:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__field(a, 0).a;
    this.f = r;
  }
}

void flow_super_arg_field__field() {
  p('fixture.dart:139:6 flow_super_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Baseflow_super_arg_field__elem {
  final int a;
  final int b;
  Baseflow_super_arg_field__elem(this.a, this.b);
}

class Derivedflow_super_arg_field__elem extends Baseflow_super_arg_field__elem {
  Derivedflow_super_arg_field__elem(super.a, super.b);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:158:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__elem(a, 0).a;
  return <int>[r];
}

void flow_super_arg_field__elem() {
  p('fixture.dart:166:6 flow_super_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Basectrl_1__call {
  final int a;
  final int b;
  Basectrl_1__call(this.a, this.b);
}

class Derivedctrl_1__call extends Basectrl_1__call {
  Derivedctrl_1__call(super.a, super.b);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:184:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__call(a, 0).a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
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
  p('fixture.dart:209:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:216:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__generic(a, 0).a;
  return r;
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
  p('fixture.dart:235:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:238:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__closure(a, 0).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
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
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:264:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__iface(a, 0).a;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:273:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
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

  void run(int ctxSrc) {
    p('fixture.dart:294:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__field(a, 0).a;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:303:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Basectrl_1__elem {
  final int a;
  final int b;
  Basectrl_1__elem(this.a, this.b);
}

class Derivedctrl_1__elem extends Basectrl_1__elem {
  Derivedctrl_1__elem(super.a, super.b);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:322:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__elem(a, 0).a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:330:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field__call': flow_super_arg_field__call, 'flow_super_arg_field__generic': flow_super_arg_field__generic, 'flow_super_arg_field__closure': flow_super_arg_field__closure, 'flow_super_arg_field__iface': flow_super_arg_field__iface, 'flow_super_arg_field__field': flow_super_arg_field__field, 'flow_super_arg_field__elem': flow_super_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
