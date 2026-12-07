import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ilflow_init_list_arg_field__call {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__call(int v) : a = v, b = 0;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:19:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__call(a).a;
  sink(r);
}

void flow_init_list_arg_field__call() {
  p('fixture.dart:27:6 flow_init_list_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Ilflow_init_list_arg_field__generic {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__generic(int v) : a = v, b = 0;
}

void flow_init_list_arg_field__generic() {
  p('fixture.dart:39:6 flow_init_list_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__generic(a).a;
  sink(r);
}

class Ilflow_init_list_arg_field__file {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__file(int v) : a = v, b = 0;
}

void flow_init_list_arg_field__file() {
  p('fixture.dart:60:6 flow_init_list_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_init_list_arg_field__pkg() {
  p('fixture.dart:66:6 flow_init_list_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Ilflow_init_list_arg_field__closure {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__closure(int v) : a = v, b = 0;
}

void flow_init_list_arg_field__closure() {
  p('fixture.dart:78:6 flow_init_list_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Ilflow_init_list_arg_field__iface {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__iface(int v) : a = v, b = 0;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:102:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__iface(a).a;
    sink(r);
  }
}

void flow_init_list_arg_field__iface() {
  p('fixture.dart:111:6 flow_init_list_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Ilflow_init_list_arg_field__field {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__field(int v) : a = v, b = 0;
}

class CtxBoxE {
  int f = 0;
}

void flow_init_list_arg_field__field() {
  p('fixture.dart:128:6 flow_init_list_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__field(a).a;
  sink(r);
}

class Ilflow_init_list_arg_field__elem {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__elem(int v) : a = v, b = 0;
}

void flow_init_list_arg_field__elem() {
  p('fixture.dart:146:6 flow_init_list_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__elem(a).a;
  sink(r);
}

class Ilctrl_1__call {
  final int a;
  final int b;
  Ilctrl_1__call(int v) : a = v, b = 0;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:163:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__call(a).a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:171:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Ilctrl_1__generic {
  final int a;
  final int b;
  Ilctrl_1__generic(int v) : a = v, b = 0;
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
  final r = Ilctrl_1__generic(a).a;
  sink(r);
}

class Ilctrl_1__file {
  final int a;
  final int b;
  Ilctrl_1__file(int v) : a = v, b = 0;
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

class Ilctrl_1__closure {
  final int a;
  final int b;
  Ilctrl_1__closure(int v) : a = v, b = 0;
}

void ctrl_1__closure() {
  p('fixture.dart:222:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:225:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Ilctrl_1__iface {
  final int a;
  final int b;
  Ilctrl_1__iface(int v) : a = v, b = 0;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:246:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__iface(a).a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:255:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Ilctrl_1__field {
  final int a;
  final int b;
  Ilctrl_1__field(int v) : a = v, b = 0;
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
  final r = Ilctrl_1__field(a).a;
  sink(r);
}

class Ilctrl_1__elem {
  final int a;
  final int b;
  Ilctrl_1__elem(int v) : a = v, b = 0;
}

void ctrl_1__elem() {
  p('fixture.dart:290:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__elem(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_list_arg_field__call': flow_init_list_arg_field__call, 'flow_init_list_arg_field__generic': flow_init_list_arg_field__generic, 'flow_init_list_arg_field__file': flow_init_list_arg_field__file, 'flow_init_list_arg_field__pkg': flow_init_list_arg_field__pkg, 'flow_init_list_arg_field__closure': flow_init_list_arg_field__closure, 'flow_init_list_arg_field__iface': flow_init_list_arg_field__iface, 'flow_init_list_arg_field__field': flow_init_list_arg_field__field, 'flow_init_list_arg_field__elem': flow_init_list_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
