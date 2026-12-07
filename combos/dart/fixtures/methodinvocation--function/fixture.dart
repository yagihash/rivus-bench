import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfnflow_fn_arg_result__call(int a) {
  p('fixture.dart:10:5 idfnflow_fn_arg_result__call');
  return a;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__call(a);
  sink(r);
}

void flow_fn_arg_result__call() {
  p('fixture.dart:23:6 flow_fn_arg_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int idfnflow_fn_arg_result__generic(int a) {
  p('fixture.dart:29:5 idfnflow_fn_arg_result__generic');
  return a;
}

void flow_fn_arg_result__generic() {
  p('fixture.dart:34:6 flow_fn_arg_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__generic(a);
  sink(r);
}

int idfnflow_fn_arg_result__closure(int a) {
  p('fixture.dart:49:5 idfnflow_fn_arg_result__closure');
  return a;
}

void flow_fn_arg_result__closure() {
  p('fixture.dart:54:6 flow_fn_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__closure(a);
    sink(r);
  };
  ctxCl();
}

int idfnflow_fn_arg_result__iface(int a) {
  p('fixture.dart:67:5 idfnflow_fn_arg_result__iface');
  return a;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:77:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__iface(a);
    sink(r);
  }
}

void flow_fn_arg_result__iface() {
  p('fixture.dart:86:6 flow_fn_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int idfnflow_fn_arg_result__field(int a) {
  p('fixture.dart:93:5 idfnflow_fn_arg_result__field');
  return a;
}

class CtxBoxE {
  int f = 0;
}

void flow_fn_arg_result__field() {
  p('fixture.dart:102:6 flow_fn_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__field(a);
  sink(r);
}

int idfnflow_fn_arg_result__elem(int a) {
  p('fixture.dart:114:5 idfnflow_fn_arg_result__elem');
  return a;
}

void flow_fn_arg_result__elem() {
  p('fixture.dart:119:6 flow_fn_arg_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__elem(a);
  sink(r);
}

int idfnctrl_1__call(int a) {
  p('fixture.dart:130:5 idfnctrl_1__call');
  return a;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int idfnctrl_1__generic(int a) {
  p('fixture.dart:149:5 idfnctrl_1__generic');
  return a;
}

void ctrl_1__generic() {
  p('fixture.dart:154:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:160:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__generic(a);
  sink(r);
}

int idfnctrl_1__closure(int a) {
  p('fixture.dart:169:5 idfnctrl_1__closure');
  return a;
}

void ctrl_1__closure() {
  p('fixture.dart:174:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:177:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int idfnctrl_1__iface(int a) {
  p('fixture.dart:187:5 idfnctrl_1__iface');
  return a;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int idfnctrl_1__field(int a) {
  p('fixture.dart:213:5 idfnctrl_1__field');
  return a;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:222:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__field(a);
  sink(r);
}

int idfnctrl_1__elem(int a) {
  p('fixture.dart:234:5 idfnctrl_1__elem');
  return a;
}

void ctrl_1__elem() {
  p('fixture.dart:239:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__elem(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__call': flow_fn_arg_result__call, 'flow_fn_arg_result__generic': flow_fn_arg_result__generic, 'flow_fn_arg_result__closure': flow_fn_arg_result__closure, 'flow_fn_arg_result__iface': flow_fn_arg_result__iface, 'flow_fn_arg_result__field': flow_fn_arg_result__field, 'flow_fn_arg_result__elem': flow_fn_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
