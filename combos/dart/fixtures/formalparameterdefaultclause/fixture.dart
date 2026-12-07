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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__call(a);
  final r2 = growflow_default_kept_arg__call(-5, b);
  final r = r1 + r2;
  sink(r);
}

void flow_default_kept_arg__call() {
  p('fixture.dart:26:6 flow_default_kept_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int growflow_default_kept_arg__generic(int x, [int y = -5]) {
  p('fixture.dart:32:5 growflow_default_kept_arg__generic');
  return x + y;
}

void flow_default_kept_arg__generic() {
  p('fixture.dart:37:6 flow_default_kept_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__generic(a);
  final r2 = growflow_default_kept_arg__generic(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growflow_default_kept_arg__closure(int x, [int y = -5]) {
  p('fixture.dart:55:5 growflow_default_kept_arg__closure');
  return x + y;
}

void flow_default_kept_arg__closure() {
  p('fixture.dart:60:6 flow_default_kept_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__closure(a);
    final r2 = growflow_default_kept_arg__closure(-5, b);
    final r = r1 + r2;
    sink(r);
  };
  ctxCl();
}

int growflow_default_kept_arg__iface(int x, [int y = -5]) {
  p('fixture.dart:76:5 growflow_default_kept_arg__iface');
  return x + y;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:86:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__iface(a);
    final r2 = growflow_default_kept_arg__iface(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

void flow_default_kept_arg__iface() {
  p('fixture.dart:98:6 flow_default_kept_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int growflow_default_kept_arg__field(int x, [int y = -5]) {
  p('fixture.dart:105:5 growflow_default_kept_arg__field');
  return x + y;
}

class CtxBoxE {
  int f = 0;
}

void flow_default_kept_arg__field() {
  p('fixture.dart:114:6 flow_default_kept_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__field(a);
  final r2 = growflow_default_kept_arg__field(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growflow_default_kept_arg__elem(int x, [int y = -5]) {
  p('fixture.dart:129:5 growflow_default_kept_arg__elem');
  return x + y;
}

void flow_default_kept_arg__elem() {
  p('fixture.dart:134:6 flow_default_kept_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__elem(a);
  final r2 = growflow_default_kept_arg__elem(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__call(int x, [int y = -5]) {
  p('fixture.dart:148:5 growctrl_1__call');
  return x + y;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:153:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__call(a);
  final r2 = growctrl_1__call(-5, b);
  final r = r1 + r2;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int growctrl_1__generic(int x, [int y = -5]) {
  p('fixture.dart:170:5 growctrl_1__generic');
  return x + y;
}

void ctrl_1__generic() {
  p('fixture.dart:175:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:181:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__generic(a);
  final r2 = growctrl_1__generic(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__closure(int x, [int y = -5]) {
  p('fixture.dart:193:5 growctrl_1__closure');
  return x + y;
}

void ctrl_1__closure() {
  p('fixture.dart:198:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:201:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__closure(a);
    final r2 = growctrl_1__closure(-5, b);
    final r = r1 + r2;
    sink(r);
  };
  ctxCl();
}

int growctrl_1__iface(int x, [int y = -5]) {
  p('fixture.dart:214:5 growctrl_1__iface');
  return x + y;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:224:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__iface(a);
    final r2 = growctrl_1__iface(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:236:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int growctrl_1__field(int x, [int y = -5]) {
  p('fixture.dart:243:5 growctrl_1__field');
  return x + y;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:252:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__field(a);
  final r2 = growctrl_1__field(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__elem(int x, [int y = -5]) {
  p('fixture.dart:267:5 growctrl_1__elem');
  return x + y;
}

void ctrl_1__elem() {
  p('fixture.dart:272:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__elem(a);
  final r2 = growctrl_1__elem(-5, b);
  final r = r1 + r2;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__call': flow_default_kept_arg__call, 'flow_default_kept_arg__generic': flow_default_kept_arg__generic, 'flow_default_kept_arg__closure': flow_default_kept_arg__closure, 'flow_default_kept_arg__iface': flow_default_kept_arg__iface, 'flow_default_kept_arg__field': flow_default_kept_arg__field, 'flow_default_kept_arg__elem': flow_default_kept_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
