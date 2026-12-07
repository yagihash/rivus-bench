import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_sync_return__call(int v) {
  p('fixture.dart:10:5 giveflow_sync_return__call');
  return v;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__call(a);
  sink(r);
}

void flow_sync_return__call() {
  p('fixture.dart:23:6 flow_sync_return__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int giveflow_sync_return__generic(int v) {
  p('fixture.dart:29:5 giveflow_sync_return__generic');
  return v;
}

void flow_sync_return__generic() {
  p('fixture.dart:34:6 flow_sync_return__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__generic(a);
  sink(r);
}

int giveflow_sync_return__closure(int v) {
  p('fixture.dart:49:5 giveflow_sync_return__closure');
  return v;
}

void flow_sync_return__closure() {
  p('fixture.dart:54:6 flow_sync_return__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_sync_return__closure(a);
    sink(r);
  };
  ctxCl();
}

int giveflow_sync_return__iface(int v) {
  p('fixture.dart:67:5 giveflow_sync_return__iface');
  return v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:77:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_sync_return__iface(a);
    sink(r);
  }
}

void flow_sync_return__iface() {
  p('fixture.dart:86:6 flow_sync_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int giveflow_sync_return__field(int v) {
  p('fixture.dart:93:5 giveflow_sync_return__field');
  return v;
}

class CtxBoxE {
  int f = 0;
}

void flow_sync_return__field() {
  p('fixture.dart:102:6 flow_sync_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__field(a);
  sink(r);
}

int giveflow_sync_return__elem(int v) {
  p('fixture.dart:114:5 giveflow_sync_return__elem');
  return v;
}

void flow_sync_return__elem() {
  p('fixture.dart:119:6 flow_sync_return__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__elem(a);
  sink(r);
}

int givectrl_1__call(int v) {
  p('fixture.dart:130:5 givectrl_1__call');
  return v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int givectrl_1__generic(int v) {
  p('fixture.dart:149:5 givectrl_1__generic');
  return v;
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
  final r = givectrl_1__generic(a);
  sink(r);
}

int givectrl_1__closure(int v) {
  p('fixture.dart:169:5 givectrl_1__closure');
  return v;
}

void ctrl_1__closure() {
  p('fixture.dart:174:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:177:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int givectrl_1__iface(int v) {
  p('fixture.dart:187:5 givectrl_1__iface');
  return v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int givectrl_1__field(int v) {
  p('fixture.dart:213:5 givectrl_1__field');
  return v;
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
  final r = givectrl_1__field(a);
  sink(r);
}

int givectrl_1__elem(int v) {
  p('fixture.dart:234:5 givectrl_1__elem');
  return v;
}

void ctrl_1__elem() {
  p('fixture.dart:239:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__elem(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_return__call': flow_sync_return__call, 'flow_sync_return__generic': flow_sync_return__generic, 'flow_sync_return__closure': flow_sync_return__closure, 'flow_sync_return__iface': flow_sync_return__iface, 'flow_sync_return__field': flow_sync_return__field, 'flow_sync_return__elem': flow_sync_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
