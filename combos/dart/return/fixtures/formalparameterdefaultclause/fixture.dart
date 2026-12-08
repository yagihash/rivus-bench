import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int growflow_default_kept_arg__call(int x, [int y = -5]) {
  p('fixture.dart:10:5 growflow_default_kept_arg__call');
  return x + y;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__call(a);
  final r2 = growflow_default_kept_arg__call(-5, b);
  final r = r1 + r2;
  return r;
}

void flow_default_kept_arg__call() {
  p('fixture.dart:26:6 flow_default_kept_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int growflow_default_kept_arg__generic(int x, [int y = -5]) {
  p('fixture.dart:33:5 growflow_default_kept_arg__generic');
  return x + y;
}

void flow_default_kept_arg__generic() {
  p('fixture.dart:38:6 flow_default_kept_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__generic(a);
  final r2 = growflow_default_kept_arg__generic(-5, b);
  final r = r1 + r2;
  return r;
}

int growflow_default_kept_arg__closure(int x, [int y = -5]) {
  p('fixture.dart:57:5 growflow_default_kept_arg__closure');
  return x + y;
}

void flow_default_kept_arg__closure() {
  p('fixture.dart:62:6 flow_default_kept_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:65:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__closure(a);
    final r2 = growflow_default_kept_arg__closure(-5, b);
    final r = r1 + r2;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int growflow_default_kept_arg__iface(int x, [int y = -5]) {
  p('fixture.dart:79:5 growflow_default_kept_arg__iface');
  return x + y;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:89:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__iface(a);
    final r2 = growflow_default_kept_arg__iface(-5, b);
    final r = r1 + r2;
    return r;
  }
}

void flow_default_kept_arg__iface() {
  p('fixture.dart:101:6 flow_default_kept_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int growflow_default_kept_arg__field(int x, [int y = -5]) {
  p('fixture.dart:109:5 growflow_default_kept_arg__field');
  return x + y;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:117:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__field(a);
    final r2 = growflow_default_kept_arg__field(-5, b);
    final r = r1 + r2;
    this.f = r;
  }
}

void flow_default_kept_arg__field() {
  p('fixture.dart:129:6 flow_default_kept_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int growflow_default_kept_arg__elem(int x, [int y = -5]) {
  p('fixture.dart:138:5 growflow_default_kept_arg__elem');
  return x + y;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:143:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__elem(a);
  final r2 = growflow_default_kept_arg__elem(-5, b);
  final r = r1 + r2;
  return <int>[r];
}

void flow_default_kept_arg__elem() {
  p('fixture.dart:154:6 flow_default_kept_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int growctrl_1__call(int x, [int y = -5]) {
  p('fixture.dart:162:5 growctrl_1__call');
  return x + y;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:167:5 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__call(a);
  final r2 = growctrl_1__call(-5, b);
  final r = r1 + r2;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int growctrl_1__generic(int x, [int y = -5]) {
  p('fixture.dart:185:5 growctrl_1__generic');
  return x + y;
}

void ctrl_1__generic() {
  p('fixture.dart:190:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:197:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__generic(a);
  final r2 = growctrl_1__generic(-5, b);
  final r = r1 + r2;
  return r;
}

int growctrl_1__closure(int x, [int y = -5]) {
  p('fixture.dart:209:5 growctrl_1__closure');
  return x + y;
}

void ctrl_1__closure() {
  p('fixture.dart:214:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:217:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__closure(a);
    final r2 = growctrl_1__closure(-5, b);
    final r = r1 + r2;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int growctrl_1__iface(int x, [int y = -5]) {
  p('fixture.dart:231:5 growctrl_1__iface');
  return x + y;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:241:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__iface(a);
    final r2 = growctrl_1__iface(-5, b);
    final r = r1 + r2;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int growctrl_1__field(int x, [int y = -5]) {
  p('fixture.dart:261:5 growctrl_1__field');
  return x + y;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:269:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__field(a);
    final r2 = growctrl_1__field(-5, b);
    final r = r1 + r2;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:281:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int growctrl_1__elem(int x, [int y = -5]) {
  p('fixture.dart:290:5 growctrl_1__elem');
  return x + y;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:295:11 ctxElemC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__elem(a);
  final r2 = growctrl_1__elem(-5, b);
  final r = r1 + r2;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:306:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__call': flow_default_kept_arg__call, 'flow_default_kept_arg__generic': flow_default_kept_arg__generic, 'flow_default_kept_arg__closure': flow_default_kept_arg__closure, 'flow_default_kept_arg__iface': flow_default_kept_arg__iface, 'flow_default_kept_arg__field': flow_default_kept_arg__field, 'flow_default_kept_arg__elem': flow_default_kept_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
