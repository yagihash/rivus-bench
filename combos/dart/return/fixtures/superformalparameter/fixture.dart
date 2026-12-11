import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Spflow_superformal_arg_field__call {
  final int a;

  Spflow_superformal_arg_field__call(this.a) {
    p('fixture.dart:16:3 Spflow_superformal_arg_field__call');
  }
}

class Sqflow_superformal_arg_field__call extends Spflow_superformal_arg_field__call {
  Sqflow_superformal_arg_field__call(super.a);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:25:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__call(a).a;
  return r;
}

void flow_superformal_arg_field__call() {
  p('fixture.dart:33:6 flow_superformal_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Spflow_superformal_arg_field__generic {
  final int a;

  Spflow_superformal_arg_field__generic(this.a) {
    p('fixture.dart:43:3 Spflow_superformal_arg_field__generic');
  }
}

class Sqflow_superformal_arg_field__generic extends Spflow_superformal_arg_field__generic {
  Sqflow_superformal_arg_field__generic(super.a);
}

void flow_superformal_arg_field__generic() {
  p('fixture.dart:52:6 flow_superformal_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__generic(a).a;
  return r;
}

class Spflow_superformal_arg_field__file {
  final int a;

  Spflow_superformal_arg_field__file(this.a) {
    p('fixture.dart:71:3 Spflow_superformal_arg_field__file');
  }
}

class Sqflow_superformal_arg_field__file extends Spflow_superformal_arg_field__file {
  Sqflow_superformal_arg_field__file(super.a);
}

void flow_superformal_arg_field__file() {
  p('fixture.dart:80:6 flow_superformal_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_superformal_arg_field__pkg() {
  p('fixture.dart:87:6 flow_superformal_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Spflow_superformal_arg_field__closure {
  final int a;

  Spflow_superformal_arg_field__closure(this.a) {
    p('fixture.dart:97:3 Spflow_superformal_arg_field__closure');
  }
}

class Sqflow_superformal_arg_field__closure extends Spflow_superformal_arg_field__closure {
  Sqflow_superformal_arg_field__closure(super.a);
}

void flow_superformal_arg_field__closure() {
  p('fixture.dart:106:6 flow_superformal_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Spflow_superformal_arg_field__iface {
  final int a;

  Spflow_superformal_arg_field__iface(this.a) {
    p('fixture.dart:123:3 Spflow_superformal_arg_field__iface');
  }
}

class Sqflow_superformal_arg_field__iface extends Spflow_superformal_arg_field__iface {
  Sqflow_superformal_arg_field__iface(super.a);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:137:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__iface(a).a;
    return r;
  }
}

void flow_superformal_arg_field__iface() {
  p('fixture.dart:146:6 flow_superformal_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Spflow_superformal_arg_field__field {
  final int a;

  Spflow_superformal_arg_field__field(this.a) {
    p('fixture.dart:157:3 Spflow_superformal_arg_field__field');
  }
}

class Sqflow_superformal_arg_field__field extends Spflow_superformal_arg_field__field {
  Sqflow_superformal_arg_field__field(super.a);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:169:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__field(a).a;
    this.f = r;
  }
}

void flow_superformal_arg_field__field() {
  p('fixture.dart:178:6 flow_superformal_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Spflow_superformal_arg_field__elem {
  final int a;

  Spflow_superformal_arg_field__elem(this.a) {
    p('fixture.dart:190:3 Spflow_superformal_arg_field__elem');
  }
}

class Sqflow_superformal_arg_field__elem extends Spflow_superformal_arg_field__elem {
  Sqflow_superformal_arg_field__elem(super.a);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:199:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__elem(a).a;
  return <int>[r];
}

void flow_superformal_arg_field__elem() {
  p('fixture.dart:207:6 flow_superformal_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Spctrl_1__call {
  final int a;

  Spctrl_1__call(this.a) {
    p('fixture.dart:218:3 Spctrl_1__call');
  }
}

class Sqctrl_1__call extends Spctrl_1__call {
  Sqctrl_1__call(super.a);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:227:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__call(a).a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:235:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Spctrl_1__generic {
  final int a;

  Spctrl_1__generic(this.a) {
    p('fixture.dart:245:3 Spctrl_1__generic');
  }
}

class Sqctrl_1__generic extends Spctrl_1__generic {
  Sqctrl_1__generic(super.a);
}

void ctrl_1__generic() {
  p('fixture.dart:254:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:261:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__generic(a).a;
  return r;
}

class Spctrl_1__file {
  final int a;

  Spctrl_1__file(this.a) {
    p('fixture.dart:273:3 Spctrl_1__file');
  }
}

class Sqctrl_1__file extends Spctrl_1__file {
  Sqctrl_1__file(super.a);
}

void ctrl_1__file() {
  p('fixture.dart:282:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:289:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Spctrl_1__closure {
  final int a;

  Spctrl_1__closure(this.a) {
    p('fixture.dart:299:3 Spctrl_1__closure');
  }
}

class Sqctrl_1__closure extends Spctrl_1__closure {
  Sqctrl_1__closure(super.a);
}

void ctrl_1__closure() {
  p('fixture.dart:308:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:311:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Spctrl_1__iface {
  final int a;

  Spctrl_1__iface(this.a) {
    p('fixture.dart:325:3 Spctrl_1__iface');
  }
}

class Sqctrl_1__iface extends Spctrl_1__iface {
  Sqctrl_1__iface(super.a);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:339:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__iface(a).a;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:348:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Spctrl_1__field {
  final int a;

  Spctrl_1__field(this.a) {
    p('fixture.dart:359:3 Spctrl_1__field');
  }
}

class Sqctrl_1__field extends Spctrl_1__field {
  Sqctrl_1__field(super.a);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:371:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__field(a).a;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:380:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Spctrl_1__elem {
  final int a;

  Spctrl_1__elem(this.a) {
    p('fixture.dart:392:3 Spctrl_1__elem');
  }
}

class Sqctrl_1__elem extends Spctrl_1__elem {
  Sqctrl_1__elem(super.a);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:401:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__elem(a).a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:409:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Spflow_superformal_arg_field__mixin {
  final int a;

  Spflow_superformal_arg_field__mixin(this.a) {
    p('fixture.dart:420:3 Spflow_superformal_arg_field__mixin');
  }
}

class Sqflow_superformal_arg_field__mixin extends Spflow_superformal_arg_field__mixin {
  Sqflow_superformal_arg_field__mixin(super.a);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:430:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__mixin(a).a;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_superformal_arg_field__mixin() {
  p('fixture.dart:441:6 flow_superformal_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Spctrl_1__mixin {
  final int a;

  Spctrl_1__mixin(this.a) {
    p('fixture.dart:452:3 Spctrl_1__mixin');
  }
}

class Sqctrl_1__mixin extends Spctrl_1__mixin {
  Sqctrl_1__mixin(super.a);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:462:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__mixin(a).a;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:473:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__call': flow_superformal_arg_field__call, 'flow_superformal_arg_field__generic': flow_superformal_arg_field__generic, 'flow_superformal_arg_field__file': flow_superformal_arg_field__file, 'flow_superformal_arg_field__pkg': flow_superformal_arg_field__pkg, 'flow_superformal_arg_field__closure': flow_superformal_arg_field__closure, 'flow_superformal_arg_field__iface': flow_superformal_arg_field__iface, 'flow_superformal_arg_field__field': flow_superformal_arg_field__field, 'flow_superformal_arg_field__elem': flow_superformal_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_superformal_arg_field__mixin': flow_superformal_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
