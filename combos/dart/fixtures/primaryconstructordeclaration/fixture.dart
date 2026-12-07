import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field__call(final int x, var int y) {
  this {
    p('fixture.dart:14:3 Pdflow_primary_arg_field__call');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:19:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__call(a, -5).x;
  sink(r);
}

void flow_primary_arg_field__call() {
  p('fixture.dart:27:6 flow_primary_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Pdflow_primary_arg_field__generic(final int x, var int y) {
  this {
    p('fixture.dart:34:3 Pdflow_primary_arg_field__generic');
  }
}

void flow_primary_arg_field__generic() {
  p('fixture.dart:39:6 flow_primary_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__generic(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field__file(final int x, var int y) {
  this {
    p('fixture.dart:55:3 Pdflow_primary_arg_field__file');
  }
}

void flow_primary_arg_field__file() {
  p('fixture.dart:60:6 flow_primary_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_primary_arg_field__pkg() {
  p('fixture.dart:66:6 flow_primary_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Pdflow_primary_arg_field__closure(final int x, var int y) {
  this {
    p('fixture.dart:73:3 Pdflow_primary_arg_field__closure');
  }
}

void flow_primary_arg_field__closure() {
  p('fixture.dart:78:6 flow_primary_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__closure(a, -5).x;
    sink(r);
  };
  ctxCl();
}

class Pdflow_primary_arg_field__iface(final int x, var int y) {
  this {
    p('fixture.dart:92:3 Pdflow_primary_arg_field__iface');
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:102:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__iface(a, -5).x;
    sink(r);
  }
}

void flow_primary_arg_field__iface() {
  p('fixture.dart:111:6 flow_primary_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Pdflow_primary_arg_field__field(final int x, var int y) {
  this {
    p('fixture.dart:119:3 Pdflow_primary_arg_field__field');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_primary_arg_field__field() {
  p('fixture.dart:128:6 flow_primary_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__field(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field__elem(final int x, var int y) {
  this {
    p('fixture.dart:141:3 Pdflow_primary_arg_field__elem');
  }
}

void flow_primary_arg_field__elem() {
  p('fixture.dart:146:6 flow_primary_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__elem(a, -5).x;
  sink(r);
}

class Pdctrl_1__call(final int x, var int y) {
  this {
    p('fixture.dart:158:3 Pdctrl_1__call');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:163:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__call(a, -5).x;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:171:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Pdctrl_1__generic(final int x, var int y) {
  this {
    p('fixture.dart:178:3 Pdctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:183:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:189:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__generic(a, -5).x;
  sink(r);
}

class Pdctrl_1__file(final int x, var int y) {
  this {
    p('fixture.dart:199:3 Pdctrl_1__file');
  }
}

void ctrl_1__file() {
  p('fixture.dart:204:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:210:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Pdctrl_1__closure(final int x, var int y) {
  this {
    p('fixture.dart:217:3 Pdctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:222:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:225:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__closure(a, -5).x;
    sink(r);
  };
  ctxCl();
}

class Pdctrl_1__iface(final int x, var int y) {
  this {
    p('fixture.dart:236:3 Pdctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:246:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__iface(a, -5).x;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:255:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Pdctrl_1__field(final int x, var int y) {
  this {
    p('fixture.dart:263:3 Pdctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:272:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__field(a, -5).x;
  sink(r);
}

class Pdctrl_1__elem(final int x, var int y) {
  this {
    p('fixture.dart:285:3 Pdctrl_1__elem');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:290:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__elem(a, -5).x;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field__call': flow_primary_arg_field__call, 'flow_primary_arg_field__generic': flow_primary_arg_field__generic, 'flow_primary_arg_field__file': flow_primary_arg_field__file, 'flow_primary_arg_field__pkg': flow_primary_arg_field__pkg, 'flow_primary_arg_field__closure': flow_primary_arg_field__closure, 'flow_primary_arg_field__iface': flow_primary_arg_field__iface, 'flow_primary_arg_field__field': flow_primary_arg_field__field, 'flow_primary_arg_field__elem': flow_primary_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
