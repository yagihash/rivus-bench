import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field__call {
  final int a;

  Sbflow_super_call_arg_field__call(this.a) {
    p('fixture.dart:16:3 Sbflow_super_call_arg_field__call');
  }
}

class Sdflow_super_call_arg_field__call extends Sbflow_super_call_arg_field__call {
  Sdflow_super_call_arg_field__call(int v)
      : super(v);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:26:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__call(a).a;
  return r;
}

void flow_super_call_arg_field__call() {
  p('fixture.dart:34:6 flow_super_call_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Sbflow_super_call_arg_field__generic {
  final int a;

  Sbflow_super_call_arg_field__generic(this.a) {
    p('fixture.dart:44:3 Sbflow_super_call_arg_field__generic');
  }
}

class Sdflow_super_call_arg_field__generic extends Sbflow_super_call_arg_field__generic {
  Sdflow_super_call_arg_field__generic(int v)
      : super(v);
}

void flow_super_call_arg_field__generic() {
  p('fixture.dart:54:6 flow_super_call_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__generic(a).a;
  return r;
}

class Sbflow_super_call_arg_field__file {
  final int a;

  Sbflow_super_call_arg_field__file(this.a) {
    p('fixture.dart:73:3 Sbflow_super_call_arg_field__file');
  }
}

class Sdflow_super_call_arg_field__file extends Sbflow_super_call_arg_field__file {
  Sdflow_super_call_arg_field__file(int v)
      : super(v);
}

void flow_super_call_arg_field__file() {
  p('fixture.dart:83:6 flow_super_call_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_super_call_arg_field__pkg() {
  p('fixture.dart:90:6 flow_super_call_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Sbflow_super_call_arg_field__closure {
  final int a;

  Sbflow_super_call_arg_field__closure(this.a) {
    p('fixture.dart:100:3 Sbflow_super_call_arg_field__closure');
  }
}

class Sdflow_super_call_arg_field__closure extends Sbflow_super_call_arg_field__closure {
  Sdflow_super_call_arg_field__closure(int v)
      : super(v);
}

void flow_super_call_arg_field__closure() {
  p('fixture.dart:110:6 flow_super_call_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:113:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Sbflow_super_call_arg_field__iface {
  final int a;

  Sbflow_super_call_arg_field__iface(this.a) {
    p('fixture.dart:127:3 Sbflow_super_call_arg_field__iface');
  }
}

class Sdflow_super_call_arg_field__iface extends Sbflow_super_call_arg_field__iface {
  Sdflow_super_call_arg_field__iface(int v)
      : super(v);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:142:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__iface(a).a;
    return r;
  }
}

void flow_super_call_arg_field__iface() {
  p('fixture.dart:151:6 flow_super_call_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Sbflow_super_call_arg_field__field {
  final int a;

  Sbflow_super_call_arg_field__field(this.a) {
    p('fixture.dart:162:3 Sbflow_super_call_arg_field__field');
  }
}

class Sdflow_super_call_arg_field__field extends Sbflow_super_call_arg_field__field {
  Sdflow_super_call_arg_field__field(int v)
      : super(v);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:175:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__field(a).a;
    this.f = r;
  }
}

void flow_super_call_arg_field__field() {
  p('fixture.dart:184:6 flow_super_call_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Sbflow_super_call_arg_field__elem {
  final int a;

  Sbflow_super_call_arg_field__elem(this.a) {
    p('fixture.dart:196:3 Sbflow_super_call_arg_field__elem');
  }
}

class Sdflow_super_call_arg_field__elem extends Sbflow_super_call_arg_field__elem {
  Sdflow_super_call_arg_field__elem(int v)
      : super(v);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:206:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__elem(a).a;
  return <int>[r];
}

void flow_super_call_arg_field__elem() {
  p('fixture.dart:214:6 flow_super_call_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Sbctrl_1__call {
  final int a;

  Sbctrl_1__call(this.a) {
    p('fixture.dart:225:3 Sbctrl_1__call');
  }
}

class Sdctrl_1__call extends Sbctrl_1__call {
  Sdctrl_1__call(int v)
      : super(v);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:235:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__call(a).a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:243:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Sbctrl_1__generic {
  final int a;

  Sbctrl_1__generic(this.a) {
    p('fixture.dart:253:3 Sbctrl_1__generic');
  }
}

class Sdctrl_1__generic extends Sbctrl_1__generic {
  Sdctrl_1__generic(int v)
      : super(v);
}

void ctrl_1__generic() {
  p('fixture.dart:263:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:270:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__generic(a).a;
  return r;
}

class Sbctrl_1__file {
  final int a;

  Sbctrl_1__file(this.a) {
    p('fixture.dart:282:3 Sbctrl_1__file');
  }
}

class Sdctrl_1__file extends Sbctrl_1__file {
  Sdctrl_1__file(int v)
      : super(v);
}

void ctrl_1__file() {
  p('fixture.dart:292:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:299:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Sbctrl_1__closure {
  final int a;

  Sbctrl_1__closure(this.a) {
    p('fixture.dart:309:3 Sbctrl_1__closure');
  }
}

class Sdctrl_1__closure extends Sbctrl_1__closure {
  Sdctrl_1__closure(int v)
      : super(v);
}

void ctrl_1__closure() {
  p('fixture.dart:319:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:322:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Sbctrl_1__iface {
  final int a;

  Sbctrl_1__iface(this.a) {
    p('fixture.dart:336:3 Sbctrl_1__iface');
  }
}

class Sdctrl_1__iface extends Sbctrl_1__iface {
  Sdctrl_1__iface(int v)
      : super(v);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:351:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__iface(a).a;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:360:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Sbctrl_1__field {
  final int a;

  Sbctrl_1__field(this.a) {
    p('fixture.dart:371:3 Sbctrl_1__field');
  }
}

class Sdctrl_1__field extends Sbctrl_1__field {
  Sdctrl_1__field(int v)
      : super(v);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:384:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__field(a).a;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:393:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Sbctrl_1__elem {
  final int a;

  Sbctrl_1__elem(this.a) {
    p('fixture.dart:405:3 Sbctrl_1__elem');
  }
}

class Sdctrl_1__elem extends Sbctrl_1__elem {
  Sdctrl_1__elem(int v)
      : super(v);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:415:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__elem(a).a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:423:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Sbflow_super_call_arg_field__mixin {
  final int a;

  Sbflow_super_call_arg_field__mixin(this.a) {
    p('fixture.dart:434:3 Sbflow_super_call_arg_field__mixin');
  }
}

class Sdflow_super_call_arg_field__mixin extends Sbflow_super_call_arg_field__mixin {
  Sdflow_super_call_arg_field__mixin(int v)
      : super(v);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:445:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__mixin(a).a;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_super_call_arg_field__mixin() {
  p('fixture.dart:456:6 flow_super_call_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Sbctrl_1__mixin {
  final int a;

  Sbctrl_1__mixin(this.a) {
    p('fixture.dart:467:3 Sbctrl_1__mixin');
  }
}

class Sdctrl_1__mixin extends Sbctrl_1__mixin {
  Sdctrl_1__mixin(int v)
      : super(v);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:478:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__mixin(a).a;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:489:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__call': flow_super_call_arg_field__call, 'flow_super_call_arg_field__generic': flow_super_call_arg_field__generic, 'flow_super_call_arg_field__file': flow_super_call_arg_field__file, 'flow_super_call_arg_field__pkg': flow_super_call_arg_field__pkg, 'flow_super_call_arg_field__closure': flow_super_call_arg_field__closure, 'flow_super_call_arg_field__iface': flow_super_call_arg_field__iface, 'flow_super_call_arg_field__field': flow_super_call_arg_field__field, 'flow_super_call_arg_field__elem': flow_super_call_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_super_call_arg_field__mixin': flow_super_call_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
