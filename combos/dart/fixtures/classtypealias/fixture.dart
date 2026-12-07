import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:11:7 Bsflow_alias_mixin_super_arg__call.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__call on Bsflow_alias_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:17:7 Mxflow_alias_mixin_super_arg__call.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__call = Bsflow_alias_mixin_super_arg__call with Mxflow_alias_mixin_super_arg__call;

void ctxCallE(int ctxSrc) {
  p('fixture.dart:24:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_alias_mixin_super_arg__call() {
  p('fixture.dart:33:6 flow_alias_mixin_super_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bsflow_alias_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:40:7 Bsflow_alias_mixin_super_arg__generic.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__generic on Bsflow_alias_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:46:7 Mxflow_alias_mixin_super_arg__generic.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__generic = Bsflow_alias_mixin_super_arg__generic with Mxflow_alias_mixin_super_arg__generic;

void flow_alias_mixin_super_arg__generic() {
  p('fixture.dart:53:6 flow_alias_mixin_super_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__generic();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:70:7 Bsflow_alias_mixin_super_arg__closure.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__closure on Bsflow_alias_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:76:7 Mxflow_alias_mixin_super_arg__closure.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__closure = Bsflow_alias_mixin_super_arg__closure with Mxflow_alias_mixin_super_arg__closure;

void flow_alias_mixin_super_arg__closure() {
  p('fixture.dart:83:6 flow_alias_mixin_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:86:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

class Bsflow_alias_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:98:7 Bsflow_alias_mixin_super_arg__iface.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__iface on Bsflow_alias_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:104:7 Mxflow_alias_mixin_super_arg__iface.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__iface = Bsflow_alias_mixin_super_arg__iface with Mxflow_alias_mixin_super_arg__iface;

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:116:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_alias_mixin_super_arg__iface() {
  p('fixture.dart:126:6 flow_alias_mixin_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bsflow_alias_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:134:7 Bsflow_alias_mixin_super_arg__field.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__field on Bsflow_alias_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:140:7 Mxflow_alias_mixin_super_arg__field.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__field = Bsflow_alias_mixin_super_arg__field with Mxflow_alias_mixin_super_arg__field;

class CtxBoxE {
  int f = 0;
}

void flow_alias_mixin_super_arg__field() {
  p('fixture.dart:151:6 flow_alias_mixin_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__field();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:165:7 Bsflow_alias_mixin_super_arg__elem.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__elem on Bsflow_alias_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:171:7 Mxflow_alias_mixin_super_arg__elem.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__elem = Bsflow_alias_mixin_super_arg__elem with Mxflow_alias_mixin_super_arg__elem;

void flow_alias_mixin_super_arg__elem() {
  p('fixture.dart:178:6 flow_alias_mixin_super_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__elem();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:191:7 Bsctrl_1__call.pass');
    return v;
  }
}
mixin Mxctrl_1__call on Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:197:7 Mxctrl_1__call.pass');
    return super.pass(v);
  }
}
class ABctrl_1__call = Bsctrl_1__call with Mxctrl_1__call;

void ctxCallC(int ctxSrc) {
  p('fixture.dart:204:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:213:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:220:7 Bsctrl_1__generic.pass');
    return v;
  }
}
mixin Mxctrl_1__generic on Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:226:7 Mxctrl_1__generic.pass');
    return super.pass(v);
  }
}
class ABctrl_1__generic = Bsctrl_1__generic with Mxctrl_1__generic;

void ctrl_1__generic() {
  p('fixture.dart:233:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:239:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:250:7 Bsctrl_1__closure.pass');
    return v;
  }
}
mixin Mxctrl_1__closure on Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:256:7 Mxctrl_1__closure.pass');
    return super.pass(v);
  }
}
class ABctrl_1__closure = Bsctrl_1__closure with Mxctrl_1__closure;

void ctrl_1__closure() {
  p('fixture.dart:263:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:266:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

class Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:278:7 Bsctrl_1__iface.pass');
    return v;
  }
}
mixin Mxctrl_1__iface on Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:284:7 Mxctrl_1__iface.pass');
    return super.pass(v);
  }
}
class ABctrl_1__iface = Bsctrl_1__iface with Mxctrl_1__iface;

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:296:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:306:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:314:7 Bsctrl_1__field.pass');
    return v;
  }
}
mixin Mxctrl_1__field on Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:320:7 Mxctrl_1__field.pass');
    return super.pass(v);
  }
}
class ABctrl_1__field = Bsctrl_1__field with Mxctrl_1__field;

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:331:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:345:7 Bsctrl_1__elem.pass');
    return v;
  }
}
mixin Mxctrl_1__elem on Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:351:7 Mxctrl_1__elem.pass');
    return super.pass(v);
  }
}
class ABctrl_1__elem = Bsctrl_1__elem with Mxctrl_1__elem;

void ctrl_1__elem() {
  p('fixture.dart:358:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__call': flow_alias_mixin_super_arg__call, 'flow_alias_mixin_super_arg__generic': flow_alias_mixin_super_arg__generic, 'flow_alias_mixin_super_arg__closure': flow_alias_mixin_super_arg__closure, 'flow_alias_mixin_super_arg__iface': flow_alias_mixin_super_arg__iface, 'flow_alias_mixin_super_arg__field': flow_alias_mixin_super_arg__field, 'flow_alias_mixin_super_arg__elem': flow_alias_mixin_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
