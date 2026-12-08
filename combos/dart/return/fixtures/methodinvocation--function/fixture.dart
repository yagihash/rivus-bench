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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__call(a);
  return r;
}

void flow_fn_arg_result__call() {
  p('fixture.dart:23:6 flow_fn_arg_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int idfnflow_fn_arg_result__generic(int a) {
  p('fixture.dart:30:5 idfnflow_fn_arg_result__generic');
  return a;
}

void flow_fn_arg_result__generic() {
  p('fixture.dart:35:6 flow_fn_arg_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:42:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__generic(a);
  return r;
}

int idfnflow_fn_arg_result__closure(int a) {
  p('fixture.dart:51:5 idfnflow_fn_arg_result__closure');
  return a;
}

void flow_fn_arg_result__closure() {
  p('fixture.dart:56:6 flow_fn_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int idfnflow_fn_arg_result__iface(int a) {
  p('fixture.dart:70:5 idfnflow_fn_arg_result__iface');
  return a;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:80:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__iface(a);
    return r;
  }
}

void flow_fn_arg_result__iface() {
  p('fixture.dart:89:6 flow_fn_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int idfnflow_fn_arg_result__field(int a) {
  p('fixture.dart:97:5 idfnflow_fn_arg_result__field');
  return a;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:105:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__field(a);
    this.f = r;
  }
}

void flow_fn_arg_result__field() {
  p('fixture.dart:114:6 flow_fn_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int idfnflow_fn_arg_result__elem(int a) {
  p('fixture.dart:123:5 idfnflow_fn_arg_result__elem');
  return a;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:128:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__elem(a);
  return <int>[r];
}

void flow_fn_arg_result__elem() {
  p('fixture.dart:136:6 flow_fn_arg_result__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int idfnctrl_1__call(int a) {
  p('fixture.dart:144:5 idfnctrl_1__call');
  return a;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__call(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:157:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int idfnctrl_1__generic(int a) {
  p('fixture.dart:164:5 idfnctrl_1__generic');
  return a;
}

void ctrl_1__generic() {
  p('fixture.dart:169:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:176:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__generic(a);
  return r;
}

int idfnctrl_1__closure(int a) {
  p('fixture.dart:185:5 idfnctrl_1__closure');
  return a;
}

void ctrl_1__closure() {
  p('fixture.dart:190:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:193:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int idfnctrl_1__iface(int a) {
  p('fixture.dart:204:5 idfnctrl_1__iface');
  return a;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:214:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__iface(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:223:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int idfnctrl_1__field(int a) {
  p('fixture.dart:231:5 idfnctrl_1__field');
  return a;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:239:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__field(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:248:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int idfnctrl_1__elem(int a) {
  p('fixture.dart:257:5 idfnctrl_1__elem');
  return a;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:262:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__elem(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:270:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__call': flow_fn_arg_result__call, 'flow_fn_arg_result__generic': flow_fn_arg_result__generic, 'flow_fn_arg_result__closure': flow_fn_arg_result__closure, 'flow_fn_arg_result__iface': flow_fn_arg_result__iface, 'flow_fn_arg_result__field': flow_fn_arg_result__field, 'flow_fn_arg_result__elem': flow_fn_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
