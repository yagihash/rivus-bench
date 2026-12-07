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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:19:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void flow_extends_inherited_field__call() {
  p('fixture.dart:29:6 flow_extends_inherited_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Upflow_extends_inherited_field__generic {
  int s = 0;
  int take() {
    p('fixture.dart:37:7 Upflow_extends_inherited_field__generic.take');
    return s;
  }
}
class Downflow_extends_inherited_field__generic extends Upflow_extends_inherited_field__generic {}

void flow_extends_inherited_field__generic() {
  p('fixture.dart:44:6 flow_extends_inherited_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upflow_extends_inherited_field__closure {
  int s = 0;
  int take() {
    p('fixture.dart:63:7 Upflow_extends_inherited_field__closure.take');
    return s;
  }
}
class Downflow_extends_inherited_field__closure extends Upflow_extends_inherited_field__closure {}

void flow_extends_inherited_field__closure() {
  p('fixture.dart:70:6 flow_extends_inherited_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Upflow_extends_inherited_field__iface {
  int s = 0;
  int take() {
    p('fixture.dart:87:7 Upflow_extends_inherited_field__iface.take');
    return s;
  }
}
class Downflow_extends_inherited_field__iface extends Upflow_extends_inherited_field__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:99:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void flow_extends_inherited_field__iface() {
  p('fixture.dart:110:6 flow_extends_inherited_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Upflow_extends_inherited_field__field {
  int s = 0;
  int take() {
    p('fixture.dart:119:7 Upflow_extends_inherited_field__field.take');
    return s;
  }
}
class Downflow_extends_inherited_field__field extends Upflow_extends_inherited_field__field {}

class CtxBoxE {
  int f = 0;
}

void flow_extends_inherited_field__field() {
  p('fixture.dart:130:6 flow_extends_inherited_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upflow_extends_inherited_field__elem {
  int s = 0;
  int take() {
    p('fixture.dart:146:7 Upflow_extends_inherited_field__elem.take');
    return s;
  }
}
class Downflow_extends_inherited_field__elem extends Upflow_extends_inherited_field__elem {}

void flow_extends_inherited_field__elem() {
  p('fixture.dart:153:6 flow_extends_inherited_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:168:7 Upctrl_1__call.take');
    return s;
  }
}
class Downctrl_1__call extends Upctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:175:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:185:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Upctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:193:7 Upctrl_1__generic.take');
    return s;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:200:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:206:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:219:7 Upctrl_1__closure.take');
    return s;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:226:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:229:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Upctrl_1__iface {
  int s = 0;
  int take() {
    p('fixture.dart:243:7 Upctrl_1__iface.take');
    return s;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:255:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:266:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Upctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:275:7 Upctrl_1__field.take');
    return s;
  }
}
class Downctrl_1__field extends Upctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:286:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:302:7 Upctrl_1__elem.take');
    return s;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:309:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__call': flow_extends_inherited_field__call, 'flow_extends_inherited_field__generic': flow_extends_inherited_field__generic, 'flow_extends_inherited_field__closure': flow_extends_inherited_field__closure, 'flow_extends_inherited_field__iface': flow_extends_inherited_field__iface, 'flow_extends_inherited_field__field': flow_extends_inherited_field__field, 'flow_extends_inherited_field__elem': flow_extends_inherited_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
