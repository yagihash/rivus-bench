import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__call {
  int pass(int x) {
    p('fixture.dart:14:7 Upflow_super_method_arg__call.pass');
    return x;
  }
}
class Downflow_super_method_arg__call extends Upflow_super_method_arg__call {
  @override
  int pass(int x) {
    p('fixture.dart:21:7 Downflow_super_method_arg__call.pass');
    return super.pass(x);
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:27:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__call();
  final r = o.pass(a);
  sink(r);
}

void flow_super_method_arg__call() {
  p('fixture.dart:36:6 flow_super_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Upflow_super_method_arg__generic {
  int pass(int x) {
    p('fixture.dart:43:7 Upflow_super_method_arg__generic.pass');
    return x;
  }
}
class Downflow_super_method_arg__generic extends Upflow_super_method_arg__generic {
  @override
  int pass(int x) {
    p('fixture.dart:50:7 Downflow_super_method_arg__generic.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__generic() {
  p('fixture.dart:56:6 flow_super_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:62:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__generic();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg__file {
  int pass(int x) {
    p('fixture.dart:73:7 Upflow_super_method_arg__file.pass');
    return x;
  }
}
class Downflow_super_method_arg__file extends Upflow_super_method_arg__file {
  @override
  int pass(int x) {
    p('fixture.dart:80:7 Downflow_super_method_arg__file.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__file() {
  p('fixture.dart:86:6 flow_super_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_super_method_arg__pkg() {
  p('fixture.dart:92:6 flow_super_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Upflow_super_method_arg__closure {
  int pass(int x) {
    p('fixture.dart:99:7 Upflow_super_method_arg__closure.pass');
    return x;
  }
}
class Downflow_super_method_arg__closure extends Upflow_super_method_arg__closure {
  @override
  int pass(int x) {
    p('fixture.dart:106:7 Downflow_super_method_arg__closure.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__closure() {
  p('fixture.dart:112:6 flow_super_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:115:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__closure();
    final r = o.pass(a);
    sink(r);
  };
  ctxCl();
}

class Upflow_super_method_arg__iface {
  int pass(int x) {
    p('fixture.dart:127:7 Upflow_super_method_arg__iface.pass');
    return x;
  }
}
class Downflow_super_method_arg__iface extends Upflow_super_method_arg__iface {
  @override
  int pass(int x) {
    p('fixture.dart:134:7 Downflow_super_method_arg__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__iface();
    final r = o.pass(a);
    sink(r);
  }
}

void flow_super_method_arg__iface() {
  p('fixture.dart:155:6 flow_super_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Upflow_super_method_arg__field {
  int pass(int x) {
    p('fixture.dart:163:7 Upflow_super_method_arg__field.pass');
    return x;
  }
}
class Downflow_super_method_arg__field extends Upflow_super_method_arg__field {
  @override
  int pass(int x) {
    p('fixture.dart:170:7 Downflow_super_method_arg__field.pass');
    return super.pass(x);
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_super_method_arg__field() {
  p('fixture.dart:180:6 flow_super_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__field();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg__elem {
  int pass(int x) {
    p('fixture.dart:194:7 Upflow_super_method_arg__elem.pass');
    return x;
  }
}
class Downflow_super_method_arg__elem extends Upflow_super_method_arg__elem {
  @override
  int pass(int x) {
    p('fixture.dart:201:7 Downflow_super_method_arg__elem.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__elem() {
  p('fixture.dart:207:6 flow_super_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__elem();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__call {
  int pass(int x) {
    p('fixture.dart:220:7 Upctrl_1__call.pass');
    return x;
  }
}
class Downctrl_1__call extends Upctrl_1__call {
  @override
  int pass(int x) {
    p('fixture.dart:227:7 Downctrl_1__call.pass');
    return super.pass(x);
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:233:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  final r = o.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:242:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Upctrl_1__generic {
  int pass(int x) {
    p('fixture.dart:249:7 Upctrl_1__generic.pass');
    return x;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {
  @override
  int pass(int x) {
    p('fixture.dart:256:7 Downctrl_1__generic.pass');
    return super.pass(x);
  }
}

void ctrl_1__generic() {
  p('fixture.dart:262:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:268:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__generic();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__file {
  int pass(int x) {
    p('fixture.dart:279:7 Upctrl_1__file.pass');
    return x;
  }
}
class Downctrl_1__file extends Upctrl_1__file {
  @override
  int pass(int x) {
    p('fixture.dart:286:7 Downctrl_1__file.pass');
    return super.pass(x);
  }
}

void ctrl_1__file() {
  p('fixture.dart:292:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:298:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Upctrl_1__closure {
  int pass(int x) {
    p('fixture.dart:305:7 Upctrl_1__closure.pass');
    return x;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {
  @override
  int pass(int x) {
    p('fixture.dart:312:7 Downctrl_1__closure.pass');
    return super.pass(x);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:318:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:321:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    final r = o.pass(a);
    sink(r);
  };
  ctxCl();
}

class Upctrl_1__iface {
  int pass(int x) {
    p('fixture.dart:333:7 Upctrl_1__iface.pass');
    return x;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {
  @override
  int pass(int x) {
    p('fixture.dart:340:7 Downctrl_1__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:351:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    final r = o.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:361:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Upctrl_1__field {
  int pass(int x) {
    p('fixture.dart:369:7 Upctrl_1__field.pass');
    return x;
  }
}
class Downctrl_1__field extends Upctrl_1__field {
  @override
  int pass(int x) {
    p('fixture.dart:376:7 Downctrl_1__field.pass');
    return super.pass(x);
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:386:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__field();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__elem {
  int pass(int x) {
    p('fixture.dart:400:7 Upctrl_1__elem.pass');
    return x;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {
  @override
  int pass(int x) {
    p('fixture.dart:407:7 Downctrl_1__elem.pass');
    return super.pass(x);
  }
}

void ctrl_1__elem() {
  p('fixture.dart:413:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  final r = o.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__call': flow_super_method_arg__call, 'flow_super_method_arg__generic': flow_super_method_arg__generic, 'flow_super_method_arg__file': flow_super_method_arg__file, 'flow_super_method_arg__pkg': flow_super_method_arg__pkg, 'flow_super_method_arg__closure': flow_super_method_arg__closure, 'flow_super_method_arg__iface': flow_super_method_arg__iface, 'flow_super_method_arg__field': flow_super_method_arg__field, 'flow_super_method_arg__elem': flow_super_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
