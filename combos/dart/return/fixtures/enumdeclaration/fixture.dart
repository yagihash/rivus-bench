import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Shadeflow_enum_values_select__call { lo, hi }

int ctxCallI(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__call.values[a & 1].index;
  return r;
}

void flow_enum_values_select__call() {
  p('fixture.dart:23:6 flow_enum_values_select__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

enum Shadeflow_enum_values_select__generic { lo, hi }

void flow_enum_values_select__generic() {
  p('fixture.dart:32:6 flow_enum_values_select__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:39:5 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__generic.values[a & 1].index;
  return r;
}

enum Shadeflow_enum_values_select__file { lo, hi }

void flow_enum_values_select__file() {
  p('fixture.dart:50:6 flow_enum_values_select__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_enum_values_select__pkg() {
  p('fixture.dart:57:6 flow_enum_values_select__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

enum Shadeflow_enum_values_select__closure { lo, hi }

void flow_enum_values_select__closure() {
  p('fixture.dart:66:6 flow_enum_values_select__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__closure.values[a & 1].index;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

enum Shadeflow_enum_values_select__iface { lo, hi }

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:87:7 CtxImplI.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__iface.values[a & 1].index;
    return r;
  }
}

void flow_enum_values_select__iface() {
  p('fixture.dart:96:6 flow_enum_values_select__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

enum Shadeflow_enum_values_select__field { lo, hi }

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxI.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__field.values[a & 1].index;
    this.f = r;
  }
}

void flow_enum_values_select__field() {
  p('fixture.dart:118:6 flow_enum_values_select__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

enum Shadeflow_enum_values_select__elem { lo, hi }

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:129:11 ctxElemI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__elem.values[a & 1].index;
  return <int>[r];
}

void flow_enum_values_select__elem() {
  p('fixture.dart:137:6 flow_enum_values_select__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

enum Shadectrl_1__call { lo, hi }

int ctxCallC(int ctxSrc) {
  p('fixture.dart:147:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__call.values[a & 1].index;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:155:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

enum Shadectrl_1__generic { lo, hi }

void ctrl_1__generic() {
  p('fixture.dart:164:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:171:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__generic.values[a & 1].index;
  return r;
}

enum Shadectrl_1__file { lo, hi }

void ctrl_1__file() {
  p('fixture.dart:182:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:189:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

enum Shadectrl_1__closure { lo, hi }

void ctrl_1__closure() {
  p('fixture.dart:198:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:201:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__closure.values[a & 1].index;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

enum Shadectrl_1__iface { lo, hi }

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:219:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__iface.values[a & 1].index;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:228:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

enum Shadectrl_1__field { lo, hi }

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:241:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__field.values[a & 1].index;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:250:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

enum Shadectrl_1__elem { lo, hi }

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:261:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__elem.values[a & 1].index;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:269:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

enum Shadeflow_enum_values_select__mixin { lo, hi }

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:280:7 CtxMixinI.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__mixin.values[a & 1].index;
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_enum_values_select__mixin() {
  p('fixture.dart:291:6 flow_enum_values_select__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

enum Shadectrl_1__mixin { lo, hi }

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:302:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__mixin.values[a & 1].index;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:313:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_values_select__call': flow_enum_values_select__call, 'flow_enum_values_select__generic': flow_enum_values_select__generic, 'flow_enum_values_select__file': flow_enum_values_select__file, 'flow_enum_values_select__pkg': flow_enum_values_select__pkg, 'flow_enum_values_select__closure': flow_enum_values_select__closure, 'flow_enum_values_select__iface': flow_enum_values_select__iface, 'flow_enum_values_select__field': flow_enum_values_select__field, 'flow_enum_values_select__elem': flow_enum_values_select__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_enum_values_select__mixin': flow_enum_values_select__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
