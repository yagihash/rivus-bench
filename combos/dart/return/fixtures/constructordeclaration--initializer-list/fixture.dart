import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ilflow_init_list_arg_field__call {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__call(int v) : a = v, b = 0;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:16:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__call(a).a;
  return r;
}

void flow_init_list_arg_field__call() {
  p('fixture.dart:24:6 flow_init_list_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Ilflow_init_list_arg_field__generic {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__generic(int v) : a = v, b = 0;
}

void flow_init_list_arg_field__generic() {
  p('fixture.dart:37:6 flow_init_list_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__generic(a).a;
  return r;
}

class Ilflow_init_list_arg_field__closure {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__closure(int v) : a = v, b = 0;
}

void flow_init_list_arg_field__closure() {
  p('fixture.dart:59:6 flow_init_list_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:62:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ilflow_init_list_arg_field__iface {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__iface(int v) : a = v, b = 0;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:84:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__iface(a).a;
    return r;
  }
}

void flow_init_list_arg_field__iface() {
  p('fixture.dart:93:6 flow_init_list_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ilflow_init_list_arg_field__field {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__field(int v) : a = v, b = 0;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:110:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__field(a).a;
    this.f = r;
  }
}

void flow_init_list_arg_field__field() {
  p('fixture.dart:119:6 flow_init_list_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ilflow_init_list_arg_field__elem {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__elem(int v) : a = v, b = 0;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:134:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__elem(a).a;
  return <int>[r];
}

void flow_init_list_arg_field__elem() {
  p('fixture.dart:142:6 flow_init_list_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Ilctrl_1__call {
  final int a;
  final int b;
  Ilctrl_1__call(int v) : a = v, b = 0;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:156:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__call(a).a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Ilctrl_1__generic {
  final int a;
  final int b;
  Ilctrl_1__generic(int v) : a = v, b = 0;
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
  final r = Ilctrl_1__generic(a).a;
  return r;
}

class Ilctrl_1__closure {
  final int a;
  final int b;
  Ilctrl_1__closure(int v) : a = v, b = 0;
}

void ctrl_1__closure() {
  p('fixture.dart:199:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:202:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ilctrl_1__iface {
  final int a;
  final int b;
  Ilctrl_1__iface(int v) : a = v, b = 0;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:224:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__iface(a).a;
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

class Ilctrl_1__field {
  final int a;
  final int b;
  Ilctrl_1__field(int v) : a = v, b = 0;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:250:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__field(a).a;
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

class Ilctrl_1__elem {
  final int a;
  final int b;
  Ilctrl_1__elem(int v) : a = v, b = 0;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:274:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__elem(a).a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:282:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_list_arg_field__call': flow_init_list_arg_field__call, 'flow_init_list_arg_field__generic': flow_init_list_arg_field__generic, 'flow_init_list_arg_field__closure': flow_init_list_arg_field__closure, 'flow_init_list_arg_field__iface': flow_init_list_arg_field__iface, 'flow_init_list_arg_field__field': flow_init_list_arg_field__field, 'flow_init_list_arg_field__elem': flow_init_list_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
