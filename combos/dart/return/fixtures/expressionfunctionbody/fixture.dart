import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result__call(int v) => v; // @p 47-48 fixture.dart:10:5 giveflow_arrow_body_result__call

int ctxCallE(int ctxSrc) {
  p('fixture.dart:12:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__call(a);
  return r;
}

void flow_arrow_body_result__call() {
  p('fixture.dart:20:6 flow_arrow_body_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int giveflow_arrow_body_result__generic(int v) => v; // @p 50-51 fixture.dart:27:5 giveflow_arrow_body_result__generic

void flow_arrow_body_result__generic() {
  p('fixture.dart:29:6 flow_arrow_body_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__generic(a);
  return r;
}

int giveflow_arrow_body_result__closure(int v) => v; // @p 50-51 fixture.dart:45:5 giveflow_arrow_body_result__closure

void flow_arrow_body_result__closure() {
  p('fixture.dart:47:6 flow_arrow_body_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:50:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int giveflow_arrow_body_result__iface(int v) => v; // @p 48-49 fixture.dart:61:5 giveflow_arrow_body_result__iface

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:68:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__iface(a);
    return r;
  }
}

void flow_arrow_body_result__iface() {
  p('fixture.dart:77:6 flow_arrow_body_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int giveflow_arrow_body_result__field(int v) => v; // @p 48-49 fixture.dart:85:5 giveflow_arrow_body_result__field

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:90:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__field(a);
    this.f = r;
  }
}

void flow_arrow_body_result__field() {
  p('fixture.dart:99:6 flow_arrow_body_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int giveflow_arrow_body_result__elem(int v) => v; // @p 47-48 fixture.dart:108:5 giveflow_arrow_body_result__elem

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:110:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__elem(a);
  return <int>[r];
}

void flow_arrow_body_result__elem() {
  p('fixture.dart:118:6 flow_arrow_body_result__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int givectrl_1__call(int v) => v; // @p 31-32 fixture.dart:126:5 givectrl_1__call

int ctxCallC(int ctxSrc) {
  p('fixture.dart:128:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__call(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:136:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int givectrl_1__generic(int v) => v; // @p 34-35 fixture.dart:143:5 givectrl_1__generic

void ctrl_1__generic() {
  p('fixture.dart:145:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:152:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__generic(a);
  return r;
}

int givectrl_1__closure(int v) => v; // @p 34-35 fixture.dart:161:5 givectrl_1__closure

void ctrl_1__closure() {
  p('fixture.dart:163:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:166:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__closure(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int givectrl_1__iface(int v) => v; // @p 32-33 fixture.dart:177:5 givectrl_1__iface

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:184:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__iface(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:193:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int givectrl_1__field(int v) => v; // @p 32-33 fixture.dart:201:5 givectrl_1__field

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:206:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__field(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:215:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int givectrl_1__elem(int v) => v; // @p 31-32 fixture.dart:224:5 givectrl_1__elem

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:226:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__elem(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:234:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result__call': flow_arrow_body_result__call, 'flow_arrow_body_result__generic': flow_arrow_body_result__generic, 'flow_arrow_body_result__closure': flow_arrow_body_result__closure, 'flow_arrow_body_result__iface': flow_arrow_body_result__iface, 'flow_arrow_body_result__field': flow_arrow_body_result__field, 'flow_arrow_body_result__elem': flow_arrow_body_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
