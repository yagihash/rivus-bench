import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_extension_method_arg__call {
  int v = 0;
}

extension BxExtflow_extension_method_arg__call on Bxflow_extension_method_arg__call {
  int add(int by) {
    p('fixture.dart:15:7 BxExtflow_extension_method_arg__call.add');
    return v + by;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__call();
  final r = b.add(a);
  sink(r);
}

void flow_extension_method_arg__call() {
  p('fixture.dart:30:6 flow_extension_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_extension_method_arg__generic {
  int v = 0;
}

extension BxExtflow_extension_method_arg__generic on Bxflow_extension_method_arg__generic {
  int add(int by) {
    p('fixture.dart:41:7 BxExtflow_extension_method_arg__generic.add');
    return v + by;
  }
}

void flow_extension_method_arg__generic() {
  p('fixture.dart:47:6 flow_extension_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__generic();
  final r = b.add(a);
  sink(r);
}

class Bxflow_extension_method_arg__closure {
  int v = 0;
}

extension BxExtflow_extension_method_arg__closure on Bxflow_extension_method_arg__closure {
  int add(int by) {
    p('fixture.dart:68:7 BxExtflow_extension_method_arg__closure.add');
    return v + by;
  }
}

void flow_extension_method_arg__closure() {
  p('fixture.dart:74:6 flow_extension_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__closure();
    final r = b.add(a);
    sink(r);
  };
  ctxCl();
}

class Bxflow_extension_method_arg__iface {
  int v = 0;
}

extension BxExtflow_extension_method_arg__iface on Bxflow_extension_method_arg__iface {
  int add(int by) {
    p('fixture.dart:93:7 BxExtflow_extension_method_arg__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:104:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__iface();
    final r = b.add(a);
    sink(r);
  }
}

void flow_extension_method_arg__iface() {
  p('fixture.dart:114:6 flow_extension_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_extension_method_arg__field {
  int v = 0;
}

extension BxExtflow_extension_method_arg__field on Bxflow_extension_method_arg__field {
  int add(int by) {
    p('fixture.dart:126:7 BxExtflow_extension_method_arg__field.add');
    return v + by;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_method_arg__field() {
  p('fixture.dart:136:6 flow_extension_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__field();
  final r = b.add(a);
  sink(r);
}

class Bxflow_extension_method_arg__elem {
  int v = 0;
}

extension BxExtflow_extension_method_arg__elem on Bxflow_extension_method_arg__elem {
  int add(int by) {
    p('fixture.dart:154:7 BxExtflow_extension_method_arg__elem.add');
    return v + by;
  }
}

void flow_extension_method_arg__elem() {
  p('fixture.dart:160:6 flow_extension_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__elem();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__call {
  int v = 0;
}

extension BxExtctrl_1__call on Bxctrl_1__call {
  int add(int by) {
    p('fixture.dart:177:7 BxExtctrl_1__call.add');
    return v + by;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:183:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  final r = b.add(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  int v = 0;
}

extension BxExtctrl_1__generic on Bxctrl_1__generic {
  int add(int by) {
    p('fixture.dart:203:7 BxExtctrl_1__generic.add');
    return v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:209:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:215:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__generic();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__closure {
  int v = 0;
}

extension BxExtctrl_1__closure on Bxctrl_1__closure {
  int add(int by) {
    p('fixture.dart:230:7 BxExtctrl_1__closure.add');
    return v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:236:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:239:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__closure();
    final r = b.add(a);
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  int v = 0;
}

extension BxExtctrl_1__iface on Bxctrl_1__iface {
  int add(int by) {
    p('fixture.dart:255:7 BxExtctrl_1__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:266:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__iface();
    final r = b.add(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:276:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  int v = 0;
}

extension BxExtctrl_1__field on Bxctrl_1__field {
  int add(int by) {
    p('fixture.dart:288:7 BxExtctrl_1__field.add');
    return v + by;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:298:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__field();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__elem {
  int v = 0;
}

extension BxExtctrl_1__elem on Bxctrl_1__elem {
  int add(int by) {
    p('fixture.dart:316:7 BxExtctrl_1__elem.add');
    return v + by;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:322:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  final r = b.add(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__call': flow_extension_method_arg__call, 'flow_extension_method_arg__generic': flow_extension_method_arg__generic, 'flow_extension_method_arg__closure': flow_extension_method_arg__closure, 'flow_extension_method_arg__iface': flow_extension_method_arg__iface, 'flow_extension_method_arg__field': flow_extension_method_arg__field, 'flow_extension_method_arg__elem': flow_extension_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
