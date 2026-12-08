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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__call();
  final r = b.add(a);
  return r;
}

void flow_extension_method_arg__call() {
  p('fixture.dart:30:6 flow_extension_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bxflow_extension_method_arg__generic {
  int v = 0;
}

extension BxExtflow_extension_method_arg__generic on Bxflow_extension_method_arg__generic {
  int add(int by) {
    p('fixture.dart:42:7 BxExtflow_extension_method_arg__generic.add');
    return v + by;
  }
}

void flow_extension_method_arg__generic() {
  p('fixture.dart:48:6 flow_extension_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:55:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__generic();
  final r = b.add(a);
  return r;
}

class Bxflow_extension_method_arg__closure {
  int v = 0;
}

extension BxExtflow_extension_method_arg__closure on Bxflow_extension_method_arg__closure {
  int add(int by) {
    p('fixture.dart:70:7 BxExtflow_extension_method_arg__closure.add');
    return v + by;
  }
}

void flow_extension_method_arg__closure() {
  p('fixture.dart:76:6 flow_extension_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__closure();
    final r = b.add(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxflow_extension_method_arg__iface {
  int v = 0;
}

extension BxExtflow_extension_method_arg__iface on Bxflow_extension_method_arg__iface {
  int add(int by) {
    p('fixture.dart:96:7 BxExtflow_extension_method_arg__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:107:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__iface();
    final r = b.add(a);
    return r;
  }
}

void flow_extension_method_arg__iface() {
  p('fixture.dart:117:6 flow_extension_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxflow_extension_method_arg__field {
  int v = 0;
}

extension BxExtflow_extension_method_arg__field on Bxflow_extension_method_arg__field {
  int add(int by) {
    p('fixture.dart:130:7 BxExtflow_extension_method_arg__field.add');
    return v + by;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:139:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__field();
    final r = b.add(a);
    this.f = r;
  }
}

void flow_extension_method_arg__field() {
  p('fixture.dart:149:6 flow_extension_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxflow_extension_method_arg__elem {
  int v = 0;
}

extension BxExtflow_extension_method_arg__elem on Bxflow_extension_method_arg__elem {
  int add(int by) {
    p('fixture.dart:163:7 BxExtflow_extension_method_arg__elem.add');
    return v + by;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:169:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__elem();
  final r = b.add(a);
  return <int>[r];
}

void flow_extension_method_arg__elem() {
  p('fixture.dart:178:6 flow_extension_method_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxctrl_1__call {
  int v = 0;
}

extension BxExtctrl_1__call on Bxctrl_1__call {
  int add(int by) {
    p('fixture.dart:191:7 BxExtctrl_1__call.add');
    return v + by;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:197:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  final r = b.add(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:206:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__generic {
  int v = 0;
}

extension BxExtctrl_1__generic on Bxctrl_1__generic {
  int add(int by) {
    p('fixture.dart:218:7 BxExtctrl_1__generic.add');
    return v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:224:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:231:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__generic();
  final r = b.add(a);
  return r;
}

class Bxctrl_1__closure {
  int v = 0;
}

extension BxExtctrl_1__closure on Bxctrl_1__closure {
  int add(int by) {
    p('fixture.dart:246:7 BxExtctrl_1__closure.add');
    return v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:252:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:255:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__closure();
    final r = b.add(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxctrl_1__iface {
  int v = 0;
}

extension BxExtctrl_1__iface on Bxctrl_1__iface {
  int add(int by) {
    p('fixture.dart:272:7 BxExtctrl_1__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:283:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__iface();
    final r = b.add(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:293:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxctrl_1__field {
  int v = 0;
}

extension BxExtctrl_1__field on Bxctrl_1__field {
  int add(int by) {
    p('fixture.dart:306:7 BxExtctrl_1__field.add');
    return v + by;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:315:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__field();
    final r = b.add(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:325:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxctrl_1__elem {
  int v = 0;
}

extension BxExtctrl_1__elem on Bxctrl_1__elem {
  int add(int by) {
    p('fixture.dart:339:7 BxExtctrl_1__elem.add');
    return v + by;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:345:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  final r = b.add(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:354:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__call': flow_extension_method_arg__call, 'flow_extension_method_arg__generic': flow_extension_method_arg__generic, 'flow_extension_method_arg__closure': flow_extension_method_arg__closure, 'flow_extension_method_arg__iface': flow_extension_method_arg__iface, 'flow_extension_method_arg__field': flow_extension_method_arg__field, 'flow_extension_method_arg__elem': flow_extension_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
