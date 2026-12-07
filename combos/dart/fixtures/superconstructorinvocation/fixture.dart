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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:26:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__call(a).a;
  sink(r);
}

void flow_super_call_arg_field__call() {
  p('fixture.dart:34:6 flow_super_call_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Sbflow_super_call_arg_field__generic {
  final int a;

  Sbflow_super_call_arg_field__generic(this.a) {
    p('fixture.dart:43:3 Sbflow_super_call_arg_field__generic');
  }
}

class Sdflow_super_call_arg_field__generic extends Sbflow_super_call_arg_field__generic {
  Sdflow_super_call_arg_field__generic(int v)
      : super(v);
}

void flow_super_call_arg_field__generic() {
  p('fixture.dart:53:6 flow_super_call_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__generic(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field__file {
  final int a;

  Sbflow_super_call_arg_field__file(this.a) {
    p('fixture.dart:71:3 Sbflow_super_call_arg_field__file');
  }
}

class Sdflow_super_call_arg_field__file extends Sbflow_super_call_arg_field__file {
  Sdflow_super_call_arg_field__file(int v)
      : super(v);
}

void flow_super_call_arg_field__file() {
  p('fixture.dart:81:6 flow_super_call_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_super_call_arg_field__pkg() {
  p('fixture.dart:87:6 flow_super_call_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Sbflow_super_call_arg_field__closure {
  final int a;

  Sbflow_super_call_arg_field__closure(this.a) {
    p('fixture.dart:96:3 Sbflow_super_call_arg_field__closure');
  }
}

class Sdflow_super_call_arg_field__closure extends Sbflow_super_call_arg_field__closure {
  Sdflow_super_call_arg_field__closure(int v)
      : super(v);
}

void flow_super_call_arg_field__closure() {
  p('fixture.dart:106:6 flow_super_call_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Sbflow_super_call_arg_field__iface {
  final int a;

  Sbflow_super_call_arg_field__iface(this.a) {
    p('fixture.dart:122:3 Sbflow_super_call_arg_field__iface');
  }
}

class Sdflow_super_call_arg_field__iface extends Sbflow_super_call_arg_field__iface {
  Sdflow_super_call_arg_field__iface(int v)
      : super(v);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:137:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__iface(a).a;
    sink(r);
  }
}

void flow_super_call_arg_field__iface() {
  p('fixture.dart:146:6 flow_super_call_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Sbflow_super_call_arg_field__field {
  final int a;

  Sbflow_super_call_arg_field__field(this.a) {
    p('fixture.dart:156:3 Sbflow_super_call_arg_field__field');
  }
}

class Sdflow_super_call_arg_field__field extends Sbflow_super_call_arg_field__field {
  Sdflow_super_call_arg_field__field(int v)
      : super(v);
}

class CtxBoxE {
  int f = 0;
}

void flow_super_call_arg_field__field() {
  p('fixture.dart:170:6 flow_super_call_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__field(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field__elem {
  final int a;

  Sbflow_super_call_arg_field__elem(this.a) {
    p('fixture.dart:185:3 Sbflow_super_call_arg_field__elem');
  }
}

class Sdflow_super_call_arg_field__elem extends Sbflow_super_call_arg_field__elem {
  Sdflow_super_call_arg_field__elem(int v)
      : super(v);
}

void flow_super_call_arg_field__elem() {
  p('fixture.dart:195:6 flow_super_call_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__elem(a).a;
  sink(r);
}

class Sbctrl_1__call {
  final int a;

  Sbctrl_1__call(this.a) {
    p('fixture.dart:209:3 Sbctrl_1__call');
  }
}

class Sdctrl_1__call extends Sbctrl_1__call {
  Sdctrl_1__call(int v)
      : super(v);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:219:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__call(a).a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:227:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Sbctrl_1__generic {
  final int a;

  Sbctrl_1__generic(this.a) {
    p('fixture.dart:236:3 Sbctrl_1__generic');
  }
}

class Sdctrl_1__generic extends Sbctrl_1__generic {
  Sdctrl_1__generic(int v)
      : super(v);
}

void ctrl_1__generic() {
  p('fixture.dart:246:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:252:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__generic(a).a;
  sink(r);
}

class Sbctrl_1__file {
  final int a;

  Sbctrl_1__file(this.a) {
    p('fixture.dart:264:3 Sbctrl_1__file');
  }
}

class Sdctrl_1__file extends Sbctrl_1__file {
  Sdctrl_1__file(int v)
      : super(v);
}

void ctrl_1__file() {
  p('fixture.dart:274:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:280:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Sbctrl_1__closure {
  final int a;

  Sbctrl_1__closure(this.a) {
    p('fixture.dart:289:3 Sbctrl_1__closure');
  }
}

class Sdctrl_1__closure extends Sbctrl_1__closure {
  Sdctrl_1__closure(int v)
      : super(v);
}

void ctrl_1__closure() {
  p('fixture.dart:299:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:302:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Sbctrl_1__iface {
  final int a;

  Sbctrl_1__iface(this.a) {
    p('fixture.dart:315:3 Sbctrl_1__iface');
  }
}

class Sdctrl_1__iface extends Sbctrl_1__iface {
  Sdctrl_1__iface(int v)
      : super(v);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:330:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__iface(a).a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:339:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Sbctrl_1__field {
  final int a;

  Sbctrl_1__field(this.a) {
    p('fixture.dart:349:3 Sbctrl_1__field');
  }
}

class Sdctrl_1__field extends Sbctrl_1__field {
  Sdctrl_1__field(int v)
      : super(v);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:363:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__field(a).a;
  sink(r);
}

class Sbctrl_1__elem {
  final int a;

  Sbctrl_1__elem(this.a) {
    p('fixture.dart:378:3 Sbctrl_1__elem');
  }
}

class Sdctrl_1__elem extends Sbctrl_1__elem {
  Sdctrl_1__elem(int v)
      : super(v);
}

void ctrl_1__elem() {
  p('fixture.dart:388:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__elem(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__call': flow_super_call_arg_field__call, 'flow_super_call_arg_field__generic': flow_super_call_arg_field__generic, 'flow_super_call_arg_field__file': flow_super_call_arg_field__file, 'flow_super_call_arg_field__pkg': flow_super_call_arg_field__pkg, 'flow_super_call_arg_field__closure': flow_super_call_arg_field__closure, 'flow_super_call_arg_field__iface': flow_super_call_arg_field__iface, 'flow_super_call_arg_field__field': flow_super_call_arg_field__field, 'flow_super_call_arg_field__elem': flow_super_call_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
