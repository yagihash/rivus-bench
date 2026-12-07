import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg__call {
  int pass(int x) {
    p('fixture.dart:11:7 Passflow_mixin_method_arg__call.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__call with Passflow_mixin_method_arg__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_method_arg__call() {
  p('fixture.dart:27:6 flow_mixin_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

mixin Passflow_mixin_method_arg__generic {
  int pass(int x) {
    p('fixture.dart:34:7 Passflow_mixin_method_arg__generic.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__generic with Passflow_mixin_method_arg__generic {}

void flow_mixin_method_arg__generic() {
  p('fixture.dart:41:6 flow_mixin_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Passflow_mixin_method_arg__closure {
  int pass(int x) {
    p('fixture.dart:58:7 Passflow_mixin_method_arg__closure.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__closure with Passflow_mixin_method_arg__closure {}

void flow_mixin_method_arg__closure() {
  p('fixture.dart:65:6 flow_mixin_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:68:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Passflow_mixin_method_arg__iface {
  int pass(int x) {
    p('fixture.dart:80:7 Passflow_mixin_method_arg__iface.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__iface with Passflow_mixin_method_arg__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:92:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_method_arg__iface() {
  p('fixture.dart:102:6 flow_mixin_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

mixin Passflow_mixin_method_arg__field {
  int pass(int x) {
    p('fixture.dart:110:7 Passflow_mixin_method_arg__field.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__field with Passflow_mixin_method_arg__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_method_arg__field() {
  p('fixture.dart:121:6 flow_mixin_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__field();
  final r = h.pass(a);
  sink(r);
}

mixin Passflow_mixin_method_arg__elem {
  int pass(int x) {
    p('fixture.dart:135:7 Passflow_mixin_method_arg__elem.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__elem with Passflow_mixin_method_arg__elem {}

void flow_mixin_method_arg__elem() {
  p('fixture.dart:142:6 flow_mixin_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__call {
  int pass(int x) {
    p('fixture.dart:155:7 Passctrl_1__call.pass');
    return x;
  }
}
class Hostctrl_1__call with Passctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:162:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:171:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

mixin Passctrl_1__generic {
  int pass(int x) {
    p('fixture.dart:178:7 Passctrl_1__generic.pass');
    return x;
  }
}
class Hostctrl_1__generic with Passctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:185:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:191:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__closure {
  int pass(int x) {
    p('fixture.dart:202:7 Passctrl_1__closure.pass');
    return x;
  }
}
class Hostctrl_1__closure with Passctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:209:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:212:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Passctrl_1__iface {
  int pass(int x) {
    p('fixture.dart:224:7 Passctrl_1__iface.pass');
    return x;
  }
}
class Hostctrl_1__iface with Passctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:236:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:246:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

mixin Passctrl_1__field {
  int pass(int x) {
    p('fixture.dart:254:7 Passctrl_1__field.pass');
    return x;
  }
}
class Hostctrl_1__field with Passctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:265:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__elem {
  int pass(int x) {
    p('fixture.dart:279:7 Passctrl_1__elem.pass');
    return x;
  }
}
class Hostctrl_1__elem with Passctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:286:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__call': flow_mixin_method_arg__call, 'flow_mixin_method_arg__generic': flow_mixin_method_arg__generic, 'flow_mixin_method_arg__closure': flow_mixin_method_arg__closure, 'flow_mixin_method_arg__iface': flow_mixin_method_arg__iface, 'flow_mixin_method_arg__field': flow_mixin_method_arg__field, 'flow_mixin_method_arg__elem': flow_mixin_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
