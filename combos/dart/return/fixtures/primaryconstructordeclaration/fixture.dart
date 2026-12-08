import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field__call(final int x, var int y) {
  this {
    p('fixture.dart:11:3 Pdflow_primary_arg_field__call');
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:16:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__call(a, -5).x;
  return r;
}

void flow_primary_arg_field__call() {
  p('fixture.dart:24:6 flow_primary_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Pdflow_primary_arg_field__generic(final int x, var int y) {
  this {
    p('fixture.dart:32:3 Pdflow_primary_arg_field__generic');
  }
}

void flow_primary_arg_field__generic() {
  p('fixture.dart:37:6 flow_primary_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__generic(a, -5).x;
  return r;
}

class Pdflow_primary_arg_field__closure(final int x, var int y) {
  this {
    p('fixture.dart:54:3 Pdflow_primary_arg_field__closure');
  }
}

void flow_primary_arg_field__closure() {
  p('fixture.dart:59:6 flow_primary_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:62:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__closure(a, -5).x;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Pdflow_primary_arg_field__iface(final int x, var int y) {
  this {
    p('fixture.dart:74:3 Pdflow_primary_arg_field__iface');
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:84:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__iface(a, -5).x;
    return r;
  }
}

void flow_primary_arg_field__iface() {
  p('fixture.dart:93:6 flow_primary_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Pdflow_primary_arg_field__field(final int x, var int y) {
  this {
    p('fixture.dart:102:3 Pdflow_primary_arg_field__field');
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:110:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__field(a, -5).x;
    this.f = r;
  }
}

void flow_primary_arg_field__field() {
  p('fixture.dart:119:6 flow_primary_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Pdflow_primary_arg_field__elem(final int x, var int y) {
  this {
    p('fixture.dart:129:3 Pdflow_primary_arg_field__elem');
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:134:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__elem(a, -5).x;
  return <int>[r];
}

void flow_primary_arg_field__elem() {
  p('fixture.dart:142:6 flow_primary_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Pdctrl_1__call(final int x, var int y) {
  this {
    p('fixture.dart:151:3 Pdctrl_1__call');
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:156:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__call(a, -5).x;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Pdctrl_1__generic(final int x, var int y) {
  this {
    p('fixture.dart:172:3 Pdctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:177:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:184:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__generic(a, -5).x;
  return r;
}

class Pdctrl_1__closure(final int x, var int y) {
  this {
    p('fixture.dart:194:3 Pdctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:199:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:202:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__closure(a, -5).x;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Pdctrl_1__iface(final int x, var int y) {
  this {
    p('fixture.dart:214:3 Pdctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:224:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__iface(a, -5).x;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:233:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Pdctrl_1__field(final int x, var int y) {
  this {
    p('fixture.dart:242:3 Pdctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:250:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__field(a, -5).x;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Pdctrl_1__elem(final int x, var int y) {
  this {
    p('fixture.dart:269:3 Pdctrl_1__elem');
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:274:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__elem(a, -5).x;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:282:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field__call': flow_primary_arg_field__call, 'flow_primary_arg_field__generic': flow_primary_arg_field__generic, 'flow_primary_arg_field__closure': flow_primary_arg_field__closure, 'flow_primary_arg_field__iface': flow_primary_arg_field__iface, 'flow_primary_arg_field__field': flow_primary_arg_field__field, 'flow_primary_arg_field__elem': flow_primary_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
