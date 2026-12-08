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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__call(a);
  return r;
}

void flow_sync_return__call() {
  p('fixture.dart:23:6 flow_sync_return__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int giveflow_sync_return__generic(int v) {
  p('fixture.dart:30:5 giveflow_sync_return__generic');
  return v;
}

void flow_sync_return__generic() {
  p('fixture.dart:35:6 flow_sync_return__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:42:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__generic(a);
  return r;
}

int giveflow_sync_return__closure(int v) {
  p('fixture.dart:51:5 giveflow_sync_return__closure');
  return v;
}

void flow_sync_return__closure() {
  p('fixture.dart:56:6 flow_sync_return__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_sync_return__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int giveflow_sync_return__iface(int v) {
  p('fixture.dart:70:5 giveflow_sync_return__iface');
  return v;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:80:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_sync_return__iface(a);
    return r;
  }
}

void flow_sync_return__iface() {
  p('fixture.dart:89:6 flow_sync_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int giveflow_sync_return__field(int v) {
  p('fixture.dart:97:5 giveflow_sync_return__field');
  return v;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:105:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_sync_return__field(a);
    this.f = r;
  }
}

void flow_sync_return__field() {
  p('fixture.dart:114:6 flow_sync_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int giveflow_sync_return__elem(int v) {
  p('fixture.dart:123:5 giveflow_sync_return__elem');
  return v;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:128:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__elem(a);
  return <int>[r];
}

void flow_sync_return__elem() {
  p('fixture.dart:136:6 flow_sync_return__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int givectrl_1__call(int v) {
  p('fixture.dart:144:5 givectrl_1__call');
  return v;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__call(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:157:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int givectrl_1__generic(int v) {
  p('fixture.dart:164:5 givectrl_1__generic');
  return v;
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
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__generic(a);
  return r;
}

int givectrl_1__closure(int v) {
  p('fixture.dart:185:5 givectrl_1__closure');
  return v;
}

void ctrl_1__closure() {
  p('fixture.dart:190:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:193:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int givectrl_1__iface(int v) {
  p('fixture.dart:204:5 givectrl_1__iface');
  return v;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:214:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__iface(a);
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

int givectrl_1__field(int v) {
  p('fixture.dart:231:5 givectrl_1__field');
  return v;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:239:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__field(a);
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

int givectrl_1__elem(int v) {
  p('fixture.dart:257:5 givectrl_1__elem');
  return v;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:262:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__elem(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:270:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_return__call': flow_sync_return__call, 'flow_sync_return__generic': flow_sync_return__generic, 'flow_sync_return__closure': flow_sync_return__closure, 'flow_sync_return__iface': flow_sync_return__iface, 'flow_sync_return__field': flow_sync_return__field, 'flow_sync_return__elem': flow_sync_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
