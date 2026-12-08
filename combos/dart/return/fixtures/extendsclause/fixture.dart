import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field__call {
  int s = 0;
  int take() {
    p('fixture.dart:12:7 Upflow_extends_inherited_field__call.take');
    return s;
  }
}
class Downflow_extends_inherited_field__call extends Upflow_extends_inherited_field__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:19:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__call();
  o.s = a;
  final r = o.take();
  return r;
}

void flow_extends_inherited_field__call() {
  p('fixture.dart:29:6 flow_extends_inherited_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Upflow_extends_inherited_field__generic {
  int s = 0;
  int take() {
    p('fixture.dart:38:7 Upflow_extends_inherited_field__generic.take');
    return s;
  }
}
class Downflow_extends_inherited_field__generic extends Upflow_extends_inherited_field__generic {}

void flow_extends_inherited_field__generic() {
  p('fixture.dart:45:6 flow_extends_inherited_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Upflow_extends_inherited_field__closure {
  int s = 0;
  int take() {
    p('fixture.dart:65:7 Upflow_extends_inherited_field__closure.take');
    return s;
  }
}
class Downflow_extends_inherited_field__closure extends Upflow_extends_inherited_field__closure {}

void flow_extends_inherited_field__closure() {
  p('fixture.dart:72:6 flow_extends_inherited_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:75:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__closure();
    o.s = a;
    final r = o.take();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upflow_extends_inherited_field__iface {
  int s = 0;
  int take() {
    p('fixture.dart:90:7 Upflow_extends_inherited_field__iface.take');
    return s;
  }
}
class Downflow_extends_inherited_field__iface extends Upflow_extends_inherited_field__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:102:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__iface();
    o.s = a;
    final r = o.take();
    return r;
  }
}

void flow_extends_inherited_field__iface() {
  p('fixture.dart:113:6 flow_extends_inherited_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Upflow_extends_inherited_field__field {
  int s = 0;
  int take() {
    p('fixture.dart:123:7 Upflow_extends_inherited_field__field.take');
    return s;
  }
}
class Downflow_extends_inherited_field__field extends Upflow_extends_inherited_field__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:133:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__field();
    o.s = a;
    final r = o.take();
    this.f = r;
  }
}

void flow_extends_inherited_field__field() {
  p('fixture.dart:144:6 flow_extends_inherited_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Upflow_extends_inherited_field__elem {
  int s = 0;
  int take() {
    p('fixture.dart:155:7 Upflow_extends_inherited_field__elem.take');
    return s;
  }
}
class Downflow_extends_inherited_field__elem extends Upflow_extends_inherited_field__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:162:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void flow_extends_inherited_field__elem() {
  p('fixture.dart:172:6 flow_extends_inherited_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Upctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:182:7 Upctrl_1__call.take');
    return s;
  }
}
class Downctrl_1__call extends Upctrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:189:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  o.s = a;
  final r = o.take();
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:199:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Upctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:208:7 Upctrl_1__generic.take');
    return s;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:215:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:222:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Upctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:235:7 Upctrl_1__closure.take');
    return s;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:242:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:245:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    o.s = a;
    final r = o.take();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upctrl_1__iface {
  int s = 0;
  int take() {
    p('fixture.dart:260:7 Upctrl_1__iface.take');
    return s;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:272:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    o.s = a;
    final r = o.take();
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:283:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Upctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:293:7 Upctrl_1__field.take');
    return s;
  }
}
class Downctrl_1__field extends Upctrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:303:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__field();
    o.s = a;
    final r = o.take();
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:314:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Upctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:325:7 Upctrl_1__elem.take');
    return s;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:332:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:342:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__call': flow_extends_inherited_field__call, 'flow_extends_inherited_field__generic': flow_extends_inherited_field__generic, 'flow_extends_inherited_field__closure': flow_extends_inherited_field__closure, 'flow_extends_inherited_field__iface': flow_extends_inherited_field__iface, 'flow_extends_inherited_field__field': flow_extends_inherited_field__field, 'flow_extends_inherited_field__elem': flow_extends_inherited_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
