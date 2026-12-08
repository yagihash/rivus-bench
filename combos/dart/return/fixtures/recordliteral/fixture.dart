import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (a, b);
  return r.$1 * 2 + r.$2;
}

void flow_record_first__call() {
  p('fixture.dart:19:6 flow_record_first__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_record_first__generic() {
  p('fixture.dart:26:6 flow_record_first__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:33:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (a, b);
  return r.$1 * 2 + r.$2;
}

void flow_record_first__closure() {
  p('fixture.dart:43:6 flow_record_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:46:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = (a, b);
    return r.$1 * 2 + r.$2;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:63:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = (a, b);
    return r.$1 * 2 + r.$2;
  }
}

void flow_record_first__iface() {
  p('fixture.dart:73:6 flow_record_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:84:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = (a, b);
    this.f = r.$1 * 2 + r.$2;
  }
}

void flow_record_first__field() {
  p('fixture.dart:94:6 flow_record_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:103:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (a, b);
  return <int>[r.$1 * 2 + r.$2];
}

void flow_record_first__elem() {
  p('fixture.dart:112:6 flow_record_first__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:120:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (a, b);
  return r.$1 * 2 + r.$2;
}

void ctrl_1__call() {
  p('fixture.dart:129:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:136:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:143:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (a, b);
  return r.$1 * 2 + r.$2;
}

void ctrl_1__closure() {
  p('fixture.dart:153:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:156:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = (a, b);
    return r.$1 * 2 + r.$2;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:173:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = (a, b);
    return r.$1 * 2 + r.$2;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:183:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:194:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = (a, b);
    this.f = r.$1 * 2 + r.$2;
  }
}

void ctrl_1__field() {
  p('fixture.dart:204:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:213:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (a, b);
  return <int>[r.$1 * 2 + r.$2];
}

void ctrl_1__elem() {
  p('fixture.dart:222:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_record_first__call': flow_record_first__call, 'flow_record_first__generic': flow_record_first__generic, 'flow_record_first__closure': flow_record_first__closure, 'flow_record_first__iface': flow_record_first__iface, 'flow_record_first__field': flow_record_first__field, 'flow_record_first__elem': flow_record_first__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
