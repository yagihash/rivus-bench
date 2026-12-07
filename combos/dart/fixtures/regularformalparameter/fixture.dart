import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int twiceflow_regular_arg_param__call(x) {
  p('fixture.dart:10:5 twiceflow_regular_arg_param__call');
  return x + x;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__call(a);
  sink(r);
}

void flow_regular_arg_param__call() {
  p('fixture.dart:23:6 flow_regular_arg_param__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int twiceflow_regular_arg_param__generic(x) {
  p('fixture.dart:29:5 twiceflow_regular_arg_param__generic');
  return x + x;
}

void flow_regular_arg_param__generic() {
  p('fixture.dart:34:6 flow_regular_arg_param__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__generic(a);
  sink(r);
}

int twiceflow_regular_arg_param__closure(x) {
  p('fixture.dart:49:5 twiceflow_regular_arg_param__closure');
  return x + x;
}

void flow_regular_arg_param__closure() {
  p('fixture.dart:54:6 flow_regular_arg_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__closure(a);
    sink(r);
  };
  ctxCl();
}

int twiceflow_regular_arg_param__iface(x) {
  p('fixture.dart:67:5 twiceflow_regular_arg_param__iface');
  return x + x;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:77:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__iface(a);
    sink(r);
  }
}

void flow_regular_arg_param__iface() {
  p('fixture.dart:86:6 flow_regular_arg_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int twiceflow_regular_arg_param__field(x) {
  p('fixture.dart:93:5 twiceflow_regular_arg_param__field');
  return x + x;
}

class CtxBoxE {
  int f = 0;
}

void flow_regular_arg_param__field() {
  p('fixture.dart:102:6 flow_regular_arg_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__field(a);
  sink(r);
}

int twiceflow_regular_arg_param__elem(x) {
  p('fixture.dart:114:5 twiceflow_regular_arg_param__elem');
  return x + x;
}

void flow_regular_arg_param__elem() {
  p('fixture.dart:119:6 flow_regular_arg_param__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__elem(a);
  sink(r);
}

int twicectrl_1__call(x) {
  p('fixture.dart:130:5 twicectrl_1__call');
  return x + x;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int twicectrl_1__generic(x) {
  p('fixture.dart:149:5 twicectrl_1__generic');
  return x + x;
}

void ctrl_1__generic() {
  p('fixture.dart:154:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:160:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__generic(a);
  sink(r);
}

int twicectrl_1__closure(x) {
  p('fixture.dart:169:5 twicectrl_1__closure');
  return x + x;
}

void ctrl_1__closure() {
  p('fixture.dart:174:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:177:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int twicectrl_1__iface(x) {
  p('fixture.dart:187:5 twicectrl_1__iface');
  return x + x;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int twicectrl_1__field(x) {
  p('fixture.dart:213:5 twicectrl_1__field');
  return x + x;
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
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__field(a);
  sink(r);
}

int twicectrl_1__elem(x) {
  p('fixture.dart:234:5 twicectrl_1__elem');
  return x + x;
}

void ctrl_1__elem() {
  p('fixture.dart:239:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__elem(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param__call': flow_regular_arg_param__call, 'flow_regular_arg_param__generic': flow_regular_arg_param__generic, 'flow_regular_arg_param__closure': flow_regular_arg_param__closure, 'flow_regular_arg_param__iface': flow_regular_arg_param__iface, 'flow_regular_arg_param__field': flow_regular_arg_param__field, 'flow_regular_arg_param__elem': flow_regular_arg_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
