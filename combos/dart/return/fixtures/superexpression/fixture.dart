import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__call {
  int pass(int x) {
    p('fixture.dart:11:7 Upflow_super_method_arg__call.pass');
    return x;
  }
}
class Downflow_super_method_arg__call extends Upflow_super_method_arg__call {
  @override
  int pass(int x) {
    p('fixture.dart:18:7 Downflow_super_method_arg__call.pass');
    return super.pass(x);
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:24:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__call();
  final r = o.pass(a);
  return r;
}

void flow_super_method_arg__call() {
  p('fixture.dart:33:6 flow_super_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Upflow_super_method_arg__generic {
  int pass(int x) {
    p('fixture.dart:41:7 Upflow_super_method_arg__generic.pass');
    return x;
  }
}
class Downflow_super_method_arg__generic extends Upflow_super_method_arg__generic {
  @override
  int pass(int x) {
    p('fixture.dart:48:7 Downflow_super_method_arg__generic.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__generic() {
  p('fixture.dart:54:6 flow_super_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__generic();
  final r = o.pass(a);
  return r;
}

class Upflow_super_method_arg__closure {
  int pass(int x) {
    p('fixture.dart:72:7 Upflow_super_method_arg__closure.pass');
    return x;
  }
}
class Downflow_super_method_arg__closure extends Upflow_super_method_arg__closure {
  @override
  int pass(int x) {
    p('fixture.dart:79:7 Downflow_super_method_arg__closure.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__closure() {
  p('fixture.dart:85:6 flow_super_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:88:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__closure();
    final r = o.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upflow_super_method_arg__iface {
  int pass(int x) {
    p('fixture.dart:101:7 Upflow_super_method_arg__iface.pass');
    return x;
  }
}
class Downflow_super_method_arg__iface extends Upflow_super_method_arg__iface {
  @override
  int pass(int x) {
    p('fixture.dart:108:7 Downflow_super_method_arg__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:119:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__iface();
    final r = o.pass(a);
    return r;
  }
}

void flow_super_method_arg__iface() {
  p('fixture.dart:129:6 flow_super_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Upflow_super_method_arg__field {
  int pass(int x) {
    p('fixture.dart:138:7 Upflow_super_method_arg__field.pass');
    return x;
  }
}
class Downflow_super_method_arg__field extends Upflow_super_method_arg__field {
  @override
  int pass(int x) {
    p('fixture.dart:145:7 Downflow_super_method_arg__field.pass');
    return super.pass(x);
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:154:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__field();
    final r = o.pass(a);
    this.f = r;
  }
}

void flow_super_method_arg__field() {
  p('fixture.dart:164:6 flow_super_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Upflow_super_method_arg__elem {
  int pass(int x) {
    p('fixture.dart:174:7 Upflow_super_method_arg__elem.pass');
    return x;
  }
}
class Downflow_super_method_arg__elem extends Upflow_super_method_arg__elem {
  @override
  int pass(int x) {
    p('fixture.dart:181:7 Downflow_super_method_arg__elem.pass');
    return super.pass(x);
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:187:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__elem();
  final r = o.pass(a);
  return <int>[r];
}

void flow_super_method_arg__elem() {
  p('fixture.dart:196:6 flow_super_method_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Upctrl_1__call {
  int pass(int x) {
    p('fixture.dart:205:7 Upctrl_1__call.pass');
    return x;
  }
}
class Downctrl_1__call extends Upctrl_1__call {
  @override
  int pass(int x) {
    p('fixture.dart:212:7 Downctrl_1__call.pass');
    return super.pass(x);
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:218:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  final r = o.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:227:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Upctrl_1__generic {
  int pass(int x) {
    p('fixture.dart:235:7 Upctrl_1__generic.pass');
    return x;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {
  @override
  int pass(int x) {
    p('fixture.dart:242:7 Downctrl_1__generic.pass');
    return super.pass(x);
  }
}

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
  final o = Downctrl_1__generic();
  final r = o.pass(a);
  return r;
}

class Upctrl_1__closure {
  int pass(int x) {
    p('fixture.dart:266:7 Upctrl_1__closure.pass');
    return x;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {
  @override
  int pass(int x) {
    p('fixture.dart:273:7 Downctrl_1__closure.pass');
    return super.pass(x);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:279:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:282:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    final r = o.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upctrl_1__iface {
  int pass(int x) {
    p('fixture.dart:295:7 Upctrl_1__iface.pass');
    return x;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {
  @override
  int pass(int x) {
    p('fixture.dart:302:7 Downctrl_1__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:313:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    final r = o.pass(a);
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

class Upctrl_1__field {
  int pass(int x) {
    p('fixture.dart:332:7 Upctrl_1__field.pass');
    return x;
  }
}
class Downctrl_1__field extends Upctrl_1__field {
  @override
  int pass(int x) {
    p('fixture.dart:339:7 Downctrl_1__field.pass');
    return super.pass(x);
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:348:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__field();
    final r = o.pass(a);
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

class Upctrl_1__elem {
  int pass(int x) {
    p('fixture.dart:368:7 Upctrl_1__elem.pass');
    return x;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {
  @override
  int pass(int x) {
    p('fixture.dart:375:7 Downctrl_1__elem.pass');
    return super.pass(x);
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:381:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  final r = o.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:390:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__call': flow_super_method_arg__call, 'flow_super_method_arg__generic': flow_super_method_arg__generic, 'flow_super_method_arg__closure': flow_super_method_arg__closure, 'flow_super_method_arg__iface': flow_super_method_arg__iface, 'flow_super_method_arg__field': flow_super_method_arg__field, 'flow_super_method_arg__elem': flow_super_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
