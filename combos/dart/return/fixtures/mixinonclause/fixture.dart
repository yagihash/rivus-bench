import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_mixin_on_super_arg__call {
  int pass(int v) {
    p('fixture.dart:11:7 Bsflow_mixin_on_super_arg__call.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__call on Bsflow_mixin_on_super_arg__call {
  int pass(int v) {
    p('fixture.dart:18:7 Moflow_mixin_on_super_arg__call.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__call extends Bsflow_mixin_on_super_arg__call with Moflow_mixin_on_super_arg__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:26:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__call();
  final r = h.pass(a);
  return r;
}

void flow_mixin_on_super_arg__call() {
  p('fixture.dart:35:6 flow_mixin_on_super_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:43:7 Bsflow_mixin_on_super_arg__generic.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__generic on Bsflow_mixin_on_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:50:7 Moflow_mixin_on_super_arg__generic.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__generic extends Bsflow_mixin_on_super_arg__generic with Moflow_mixin_on_super_arg__generic {}

void flow_mixin_on_super_arg__generic() {
  p('fixture.dart:58:6 flow_mixin_on_super_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:65:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__generic();
  final r = h.pass(a);
  return r;
}

class Bsflow_mixin_on_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:76:7 Bsflow_mixin_on_super_arg__closure.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__closure on Bsflow_mixin_on_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:83:7 Moflow_mixin_on_super_arg__closure.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__closure extends Bsflow_mixin_on_super_arg__closure with Moflow_mixin_on_super_arg__closure {}

void flow_mixin_on_super_arg__closure() {
  p('fixture.dart:91:6 flow_mixin_on_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:94:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:107:7 Bsflow_mixin_on_super_arg__iface.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__iface on Bsflow_mixin_on_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:114:7 Moflow_mixin_on_super_arg__iface.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__iface extends Bsflow_mixin_on_super_arg__iface with Moflow_mixin_on_super_arg__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:127:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__iface();
    final r = h.pass(a);
    return r;
  }
}

void flow_mixin_on_super_arg__iface() {
  p('fixture.dart:137:6 flow_mixin_on_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bsflow_mixin_on_super_arg__field {
  int pass(int v) {
    p('fixture.dart:146:7 Bsflow_mixin_on_super_arg__field.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__field on Bsflow_mixin_on_super_arg__field {
  int pass(int v) {
    p('fixture.dart:153:7 Moflow_mixin_on_super_arg__field.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__field extends Bsflow_mixin_on_super_arg__field with Moflow_mixin_on_super_arg__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:164:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void flow_mixin_on_super_arg__field() {
  p('fixture.dart:174:6 flow_mixin_on_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:184:7 Bsflow_mixin_on_super_arg__elem.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__elem on Bsflow_mixin_on_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:191:7 Moflow_mixin_on_super_arg__elem.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__elem extends Bsflow_mixin_on_super_arg__elem with Moflow_mixin_on_super_arg__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:199:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__elem();
  final r = h.pass(a);
  return <int>[r];
}

void flow_mixin_on_super_arg__elem() {
  p('fixture.dart:208:6 flow_mixin_on_super_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:217:7 Bsctrl_1__call.pass');
    return v;
  }
}

mixin Moctrl_1__call on Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:224:7 Moctrl_1__call.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__call extends Bsctrl_1__call with Moctrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:232:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__call();
  final r = h.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:241:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:249:7 Bsctrl_1__generic.pass');
    return v;
  }
}

mixin Moctrl_1__generic on Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:256:7 Moctrl_1__generic.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__generic extends Bsctrl_1__generic with Moctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:264:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:271:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__generic();
  final r = h.pass(a);
  return r;
}

class Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:282:7 Bsctrl_1__closure.pass');
    return v;
  }
}

mixin Moctrl_1__closure on Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:289:7 Moctrl_1__closure.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__closure extends Bsctrl_1__closure with Moctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:297:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:300:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:313:7 Bsctrl_1__iface.pass');
    return v;
  }
}

mixin Moctrl_1__iface on Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:320:7 Moctrl_1__iface.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__iface extends Bsctrl_1__iface with Moctrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:333:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__iface();
    final r = h.pass(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:343:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:352:7 Bsctrl_1__field.pass');
    return v;
  }
}

mixin Moctrl_1__field on Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:359:7 Moctrl_1__field.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__field extends Bsctrl_1__field with Moctrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:370:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:380:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:390:7 Bsctrl_1__elem.pass');
    return v;
  }
}

mixin Moctrl_1__elem on Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:397:7 Moctrl_1__elem.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__elem extends Bsctrl_1__elem with Moctrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:405:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__elem();
  final r = h.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:414:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg__call': flow_mixin_on_super_arg__call, 'flow_mixin_on_super_arg__generic': flow_mixin_on_super_arg__generic, 'flow_mixin_on_super_arg__closure': flow_mixin_on_super_arg__closure, 'flow_mixin_on_super_arg__iface': flow_mixin_on_super_arg__iface, 'flow_mixin_on_super_arg__field': flow_mixin_on_super_arg__field, 'flow_mixin_on_super_arg__elem': flow_mixin_on_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
