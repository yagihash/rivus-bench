import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result__call(int v) => v; // @p 47-48 fixture.dart:10:5 giveflow_arrow_body_result__call

void ctxCallE(int ctxSrc) {
  p('fixture.dart:12:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__call(a);
  sink(r);
}

void flow_arrow_body_result__call() {
  p('fixture.dart:20:6 flow_arrow_body_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int giveflow_arrow_body_result__generic(int v) => v; // @p 50-51 fixture.dart:26:5 giveflow_arrow_body_result__generic

void flow_arrow_body_result__generic() {
  p('fixture.dart:28:6 flow_arrow_body_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__generic(a);
  sink(r);
}

int giveflow_arrow_body_result__closure(int v) => v; // @p 50-51 fixture.dart:43:5 giveflow_arrow_body_result__closure

void flow_arrow_body_result__closure() {
  p('fixture.dart:45:6 flow_arrow_body_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:48:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__closure(a);
    sink(r);
  };
  ctxCl();
}

int giveflow_arrow_body_result__iface(int v) => v; // @p 48-49 fixture.dart:58:5 giveflow_arrow_body_result__iface

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:65:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__iface(a);
    sink(r);
  }
}

void flow_arrow_body_result__iface() {
  p('fixture.dart:74:6 flow_arrow_body_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int giveflow_arrow_body_result__field(int v) => v; // @p 48-49 fixture.dart:81:5 giveflow_arrow_body_result__field

class CtxBoxE {
  int f = 0;
}

void flow_arrow_body_result__field() {
  p('fixture.dart:87:6 flow_arrow_body_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__field(a);
  sink(r);
}

int giveflow_arrow_body_result__elem(int v) => v; // @p 47-48 fixture.dart:99:5 giveflow_arrow_body_result__elem

void flow_arrow_body_result__elem() {
  p('fixture.dart:101:6 flow_arrow_body_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__elem(a);
  sink(r);
}

int givectrl_1__call(int v) => v; // @p 31-32 fixture.dart:112:5 givectrl_1__call

void ctxCallC(int ctxSrc) {
  p('fixture.dart:114:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:122:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int givectrl_1__generic(int v) => v; // @p 34-35 fixture.dart:128:5 givectrl_1__generic

void ctrl_1__generic() {
  p('fixture.dart:130:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:136:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__generic(a);
  sink(r);
}

int givectrl_1__closure(int v) => v; // @p 34-35 fixture.dart:145:5 givectrl_1__closure

void ctrl_1__closure() {
  p('fixture.dart:147:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:150:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int givectrl_1__iface(int v) => v; // @p 32-33 fixture.dart:160:5 givectrl_1__iface

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:167:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:176:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int givectrl_1__field(int v) => v; // @p 32-33 fixture.dart:183:5 givectrl_1__field

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:189:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__field(a);
  sink(r);
}

int givectrl_1__elem(int v) => v; // @p 31-32 fixture.dart:201:5 givectrl_1__elem

void ctrl_1__elem() {
  p('fixture.dart:203:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__elem(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result__call': flow_arrow_body_result__call, 'flow_arrow_body_result__generic': flow_arrow_body_result__generic, 'flow_arrow_body_result__closure': flow_arrow_body_result__closure, 'flow_arrow_body_result__iface': flow_arrow_body_result__iface, 'flow_arrow_body_result__field': flow_arrow_body_result__field, 'flow_arrow_body_result__elem': flow_arrow_body_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
