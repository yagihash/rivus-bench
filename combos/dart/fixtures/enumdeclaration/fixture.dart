import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Shadeflow_enum_values_select__call { lo, hi }

void ctxCallI(int ctxSrc) {
  p('fixture.dart:12:6 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__call.values[a & 1].index;
  sink(r);
}

void flow_enum_values_select__call() {
  p('fixture.dart:20:6 flow_enum_values_select__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

enum Shadeflow_enum_values_select__generic { lo, hi }

void flow_enum_values_select__generic() {
  p('fixture.dart:28:6 flow_enum_values_select__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__generic.values[a & 1].index;
  sink(r);
}

enum Shadeflow_enum_values_select__closure { lo, hi }

void flow_enum_values_select__closure() {
  p('fixture.dart:45:6 flow_enum_values_select__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:48:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__closure.values[a & 1].index;
    sink(r);
  };
  ctxCl();
}

enum Shadeflow_enum_values_select__iface { lo, hi }

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:65:8 CtxImplI.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__iface.values[a & 1].index;
    sink(r);
  }
}

void flow_enum_values_select__iface() {
  p('fixture.dart:74:6 flow_enum_values_select__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

enum Shadeflow_enum_values_select__field { lo, hi }

class CtxBoxI {
  int f = 0;
}

void flow_enum_values_select__field() {
  p('fixture.dart:87:6 flow_enum_values_select__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__field.values[a & 1].index;
  sink(r);
}

enum Shadeflow_enum_values_select__elem { lo, hi }

void flow_enum_values_select__elem() {
  p('fixture.dart:101:6 flow_enum_values_select__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__elem.values[a & 1].index;
  sink(r);
}

enum Shadectrl_1__call { lo, hi }

void ctxCallC(int ctxSrc) {
  p('fixture.dart:114:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__call.values[a & 1].index;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:122:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

enum Shadectrl_1__generic { lo, hi }

void ctrl_1__generic() {
  p('fixture.dart:130:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:136:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__generic.values[a & 1].index;
  sink(r);
}

enum Shadectrl_1__closure { lo, hi }

void ctrl_1__closure() {
  p('fixture.dart:147:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:150:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__closure.values[a & 1].index;
    sink(r);
  };
  ctxCl();
}

enum Shadectrl_1__iface { lo, hi }

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:167:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__iface.values[a & 1].index;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:176:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

enum Shadectrl_1__field { lo, hi }

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:189:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__field.values[a & 1].index;
  sink(r);
}

enum Shadectrl_1__elem { lo, hi }

void ctrl_1__elem() {
  p('fixture.dart:203:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__elem.values[a & 1].index;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_values_select__call': flow_enum_values_select__call, 'flow_enum_values_select__generic': flow_enum_values_select__generic, 'flow_enum_values_select__closure': flow_enum_values_select__closure, 'flow_enum_values_select__iface': flow_enum_values_select__iface, 'flow_enum_values_select__field': flow_enum_values_select__field, 'flow_enum_values_select__elem': flow_enum_values_select__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
