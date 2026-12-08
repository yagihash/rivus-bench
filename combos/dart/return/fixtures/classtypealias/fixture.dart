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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:24:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__call();
  final r = h.pass(a);
  return r;
}

void flow_alias_mixin_super_arg__call() {
  p('fixture.dart:33:6 flow_alias_mixin_super_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bsflow_alias_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:41:7 Bsflow_alias_mixin_super_arg__generic.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__generic on Bsflow_alias_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:47:7 Mxflow_alias_mixin_super_arg__generic.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__generic = Bsflow_alias_mixin_super_arg__generic with Mxflow_alias_mixin_super_arg__generic;

void flow_alias_mixin_super_arg__generic() {
  p('fixture.dart:54:6 flow_alias_mixin_super_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__generic();
  final r = h.pass(a);
  return r;
}

class Bsflow_alias_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:72:7 Bsflow_alias_mixin_super_arg__closure.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__closure on Bsflow_alias_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:78:7 Mxflow_alias_mixin_super_arg__closure.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__closure = Bsflow_alias_mixin_super_arg__closure with Mxflow_alias_mixin_super_arg__closure;

void flow_alias_mixin_super_arg__closure() {
  p('fixture.dart:85:6 flow_alias_mixin_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:88:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bsflow_alias_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:101:7 Bsflow_alias_mixin_super_arg__iface.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__iface on Bsflow_alias_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:107:7 Mxflow_alias_mixin_super_arg__iface.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__iface = Bsflow_alias_mixin_super_arg__iface with Mxflow_alias_mixin_super_arg__iface;

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:119:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__iface();
    final r = h.pass(a);
    return r;
  }
}

void flow_alias_mixin_super_arg__iface() {
  p('fixture.dart:129:6 flow_alias_mixin_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bsflow_alias_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:138:7 Bsflow_alias_mixin_super_arg__field.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__field on Bsflow_alias_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:144:7 Mxflow_alias_mixin_super_arg__field.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__field = Bsflow_alias_mixin_super_arg__field with Mxflow_alias_mixin_super_arg__field;

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:154:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void flow_alias_mixin_super_arg__field() {
  p('fixture.dart:164:6 flow_alias_mixin_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bsflow_alias_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:174:7 Bsflow_alias_mixin_super_arg__elem.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__elem on Bsflow_alias_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:180:7 Mxflow_alias_mixin_super_arg__elem.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__elem = Bsflow_alias_mixin_super_arg__elem with Mxflow_alias_mixin_super_arg__elem;

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:187:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__elem();
  final r = h.pass(a);
  return <int>[r];
}

void flow_alias_mixin_super_arg__elem() {
  p('fixture.dart:196:6 flow_alias_mixin_super_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:205:7 Bsctrl_1__call.pass');
    return v;
  }
}
mixin Mxctrl_1__call on Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:211:7 Mxctrl_1__call.pass');
    return super.pass(v);
  }
}
class ABctrl_1__call = Bsctrl_1__call with Mxctrl_1__call;

int ctxCallC(int ctxSrc) {
  p('fixture.dart:218:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__call();
  final r = h.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:227:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:235:7 Bsctrl_1__generic.pass');
    return v;
  }
}
mixin Mxctrl_1__generic on Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:241:7 Mxctrl_1__generic.pass');
    return super.pass(v);
  }
}
class ABctrl_1__generic = Bsctrl_1__generic with Mxctrl_1__generic;

void ctrl_1__generic() {
  p('fixture.dart:248:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:255:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__generic();
  final r = h.pass(a);
  return r;
}

class Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:266:7 Bsctrl_1__closure.pass');
    return v;
  }
}
mixin Mxctrl_1__closure on Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:272:7 Mxctrl_1__closure.pass');
    return super.pass(v);
  }
}
class ABctrl_1__closure = Bsctrl_1__closure with Mxctrl_1__closure;

void ctrl_1__closure() {
  p('fixture.dart:279:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:282:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:295:7 Bsctrl_1__iface.pass');
    return v;
  }
}
mixin Mxctrl_1__iface on Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:301:7 Mxctrl_1__iface.pass');
    return super.pass(v);
  }
}
class ABctrl_1__iface = Bsctrl_1__iface with Mxctrl_1__iface;

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:313:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__iface();
    final r = h.pass(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:323:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:332:7 Bsctrl_1__field.pass');
    return v;
  }
}
mixin Mxctrl_1__field on Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:338:7 Mxctrl_1__field.pass');
    return super.pass(v);
  }
}
class ABctrl_1__field = Bsctrl_1__field with Mxctrl_1__field;

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:348:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:358:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:368:7 Bsctrl_1__elem.pass');
    return v;
  }
}
mixin Mxctrl_1__elem on Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:374:7 Mxctrl_1__elem.pass');
    return super.pass(v);
  }
}
class ABctrl_1__elem = Bsctrl_1__elem with Mxctrl_1__elem;

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:381:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__elem();
  final r = h.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:390:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__call': flow_alias_mixin_super_arg__call, 'flow_alias_mixin_super_arg__generic': flow_alias_mixin_super_arg__generic, 'flow_alias_mixin_super_arg__closure': flow_alias_mixin_super_arg__closure, 'flow_alias_mixin_super_arg__iface': flow_alias_mixin_super_arg__iface, 'flow_alias_mixin_super_arg__field': flow_alias_mixin_super_arg__field, 'flow_alias_mixin_super_arg__elem': flow_alias_mixin_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
