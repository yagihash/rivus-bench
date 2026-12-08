import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final a = 10;
  final b = ctxSrc;
  var (c, e) = (a, b);
  final u = 30;
  return e;
}

void flow_patdecl_second__call() {
  p('fixture.dart:19:6 flow_patdecl_second__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_patdecl_second__generic() {
  p('fixture.dart:26:6 flow_patdecl_second__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:33:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = ctxSrc;
  var (c, e) = (a, b);
  final u = 30;
  return e;
}

void flow_patdecl_second__closure() {
  p('fixture.dart:43:6 flow_patdecl_second__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:46:17 func-lit');
    final a = 10;
    final b = ctxSrc;
    var (c, e) = (a, b);
    final u = 30;
    return e;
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
    final a = 10;
    final b = ctxSrc;
    var (c, e) = (a, b);
    final u = 30;
    return e;
  }
}

void flow_patdecl_second__iface() {
  p('fixture.dart:73:6 flow_patdecl_second__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:84:8 CtxBoxE.run');
    final a = 10;
    final b = ctxSrc;
    var (c, e) = (a, b);
    final u = 30;
    this.f = e;
  }
}

void flow_patdecl_second__field() {
  p('fixture.dart:94:6 flow_patdecl_second__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:103:11 ctxElemE');
  final a = 10;
  final b = ctxSrc;
  var (c, e) = (a, b);
  final u = 30;
  return <int>[e];
}

void flow_patdecl_second__elem() {
  p('fixture.dart:112:6 flow_patdecl_second__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:120:5 ctxCallC');
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = ctxSrc;
  return e;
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
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = ctxSrc;
  return e;
}

void ctrl_1__closure() {
  p('fixture.dart:153:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:156:17 func-lit');
    final a = 10;
    final b = 20;
    var (c, e) = (a, b);
    final u = ctxSrc;
    return e;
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
    final a = 10;
    final b = 20;
    var (c, e) = (a, b);
    final u = ctxSrc;
    return e;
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
    final a = 10;
    final b = 20;
    var (c, e) = (a, b);
    final u = ctxSrc;
    this.f = e;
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
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = ctxSrc;
  return <int>[e];
}

void ctrl_1__elem() {
  p('fixture.dart:222:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patdecl_second__call': flow_patdecl_second__call, 'flow_patdecl_second__generic': flow_patdecl_second__generic, 'flow_patdecl_second__closure': flow_patdecl_second__closure, 'flow_patdecl_second__iface': flow_patdecl_second__iface, 'flow_patdecl_second__field': flow_patdecl_second__field, 'flow_patdecl_second__elem': flow_patdecl_second__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
