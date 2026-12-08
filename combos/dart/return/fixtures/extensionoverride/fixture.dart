import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Eoflow_extension_override_getter__call {
  int v = 0;
}

extension EoExtflow_extension_override_getter__call on Eoflow_extension_override_getter__call {
  int get peek {
    p('fixture.dart:15:11 EoExtflow_extension_override_getter__call.peek');
    return v;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__call();
  b.v = a;
  final r = EoExtflow_extension_override_getter__call(b).peek;
  return r;
}

void flow_extension_override_getter__call() {
  p('fixture.dart:31:6 flow_extension_override_getter__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Eoflow_extension_override_getter__generic {
  int v = 0;
}

extension EoExtflow_extension_override_getter__generic on Eoflow_extension_override_getter__generic {
  int get peek {
    p('fixture.dart:43:11 EoExtflow_extension_override_getter__generic.peek');
    return v;
  }
}

void flow_extension_override_getter__generic() {
  p('fixture.dart:49:6 flow_extension_override_getter__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:56:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__generic();
  b.v = a;
  final r = EoExtflow_extension_override_getter__generic(b).peek;
  return r;
}

class Eoflow_extension_override_getter__closure {
  int v = 0;
}

extension EoExtflow_extension_override_getter__closure on Eoflow_extension_override_getter__closure {
  int get peek {
    p('fixture.dart:72:11 EoExtflow_extension_override_getter__closure.peek');
    return v;
  }
}

void flow_extension_override_getter__closure() {
  p('fixture.dart:78:6 flow_extension_override_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__closure();
    b.v = a;
    final r = EoExtflow_extension_override_getter__closure(b).peek;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Eoflow_extension_override_getter__iface {
  int v = 0;
}

extension EoExtflow_extension_override_getter__iface on Eoflow_extension_override_getter__iface {
  int get peek {
    p('fixture.dart:99:11 EoExtflow_extension_override_getter__iface.peek');
    return v;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:110:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__iface();
    b.v = a;
    final r = EoExtflow_extension_override_getter__iface(b).peek;
    return r;
  }
}

void flow_extension_override_getter__iface() {
  p('fixture.dart:121:6 flow_extension_override_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Eoflow_extension_override_getter__field {
  int v = 0;
}

extension EoExtflow_extension_override_getter__field on Eoflow_extension_override_getter__field {
  int get peek {
    p('fixture.dart:134:11 EoExtflow_extension_override_getter__field.peek');
    return v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:143:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__field();
    b.v = a;
    final r = EoExtflow_extension_override_getter__field(b).peek;
    this.f = r;
  }
}

void flow_extension_override_getter__field() {
  p('fixture.dart:154:6 flow_extension_override_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Eoflow_extension_override_getter__elem {
  int v = 0;
}

extension EoExtflow_extension_override_getter__elem on Eoflow_extension_override_getter__elem {
  int get peek {
    p('fixture.dart:168:11 EoExtflow_extension_override_getter__elem.peek');
    return v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:174:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__elem();
  b.v = a;
  final r = EoExtflow_extension_override_getter__elem(b).peek;
  return <int>[r];
}

void flow_extension_override_getter__elem() {
  p('fixture.dart:184:6 flow_extension_override_getter__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Eoctrl_1__call {
  int v = 0;
}

extension EoExtctrl_1__call on Eoctrl_1__call {
  int get peek {
    p('fixture.dart:197:11 EoExtctrl_1__call.peek');
    return v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:203:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__call();
  b.v = a;
  final r = EoExtctrl_1__call(b).peek;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:213:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Eoctrl_1__generic {
  int v = 0;
}

extension EoExtctrl_1__generic on Eoctrl_1__generic {
  int get peek {
    p('fixture.dart:225:11 EoExtctrl_1__generic.peek');
    return v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:231:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:238:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__generic();
  b.v = a;
  final r = EoExtctrl_1__generic(b).peek;
  return r;
}

class Eoctrl_1__closure {
  int v = 0;
}

extension EoExtctrl_1__closure on Eoctrl_1__closure {
  int get peek {
    p('fixture.dart:254:11 EoExtctrl_1__closure.peek');
    return v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:260:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:263:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__closure();
    b.v = a;
    final r = EoExtctrl_1__closure(b).peek;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Eoctrl_1__iface {
  int v = 0;
}

extension EoExtctrl_1__iface on Eoctrl_1__iface {
  int get peek {
    p('fixture.dart:281:11 EoExtctrl_1__iface.peek');
    return v;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:292:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__iface();
    b.v = a;
    final r = EoExtctrl_1__iface(b).peek;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Eoctrl_1__field {
  int v = 0;
}

extension EoExtctrl_1__field on Eoctrl_1__field {
  int get peek {
    p('fixture.dart:316:11 EoExtctrl_1__field.peek');
    return v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:325:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__field();
    b.v = a;
    final r = EoExtctrl_1__field(b).peek;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:336:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Eoctrl_1__elem {
  int v = 0;
}

extension EoExtctrl_1__elem on Eoctrl_1__elem {
  int get peek {
    p('fixture.dart:350:11 EoExtctrl_1__elem.peek');
    return v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:356:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__elem();
  b.v = a;
  final r = EoExtctrl_1__elem(b).peek;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:366:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__call': flow_extension_override_getter__call, 'flow_extension_override_getter__generic': flow_extension_override_getter__generic, 'flow_extension_override_getter__closure': flow_extension_override_getter__closure, 'flow_extension_override_getter__iface': flow_extension_override_getter__iface, 'flow_extension_override_getter__field': flow_extension_override_getter__field, 'flow_extension_override_getter__elem': flow_extension_override_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
