import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Shapeflow_factory_arg_field__call {
  final int n;
  Shapeflow_factory_arg_field__call._(this.n);

  factory Shapeflow_factory_arg_field__call(int n) {
    p('fixture.dart:17:11 Shapeflow_factory_arg_field__call');
    return Shapeflow_factory_arg_field__call._(n);
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:23:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__call(a).n;
  sink(r);
}

void flow_factory_arg_field__call() {
  p('fixture.dart:31:6 flow_factory_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Shapeflow_factory_arg_field__generic {
  final int n;
  Shapeflow_factory_arg_field__generic._(this.n);

  factory Shapeflow_factory_arg_field__generic(int n) {
    p('fixture.dart:41:11 Shapeflow_factory_arg_field__generic');
    return Shapeflow_factory_arg_field__generic._(n);
  }
}

void flow_factory_arg_field__generic() {
  p('fixture.dart:47:6 flow_factory_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__generic(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field__file {
  final int n;
  Shapeflow_factory_arg_field__file._(this.n);

  factory Shapeflow_factory_arg_field__file(int n) {
    p('fixture.dart:66:11 Shapeflow_factory_arg_field__file');
    return Shapeflow_factory_arg_field__file._(n);
  }
}

void flow_factory_arg_field__file() {
  p('fixture.dart:72:6 flow_factory_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_factory_arg_field__pkg() {
  p('fixture.dart:78:6 flow_factory_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Shapeflow_factory_arg_field__closure {
  final int n;
  Shapeflow_factory_arg_field__closure._(this.n);

  factory Shapeflow_factory_arg_field__closure(int n) {
    p('fixture.dart:88:11 Shapeflow_factory_arg_field__closure');
    return Shapeflow_factory_arg_field__closure._(n);
  }
}

void flow_factory_arg_field__closure() {
  p('fixture.dart:94:6 flow_factory_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Shapeflow_factory_arg_field__iface {
  final int n;
  Shapeflow_factory_arg_field__iface._(this.n);

  factory Shapeflow_factory_arg_field__iface(int n) {
    p('fixture.dart:111:11 Shapeflow_factory_arg_field__iface');
    return Shapeflow_factory_arg_field__iface._(n);
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:122:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__iface(a).n;
    sink(r);
  }
}

void flow_factory_arg_field__iface() {
  p('fixture.dart:131:6 flow_factory_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Shapeflow_factory_arg_field__field {
  final int n;
  Shapeflow_factory_arg_field__field._(this.n);

  factory Shapeflow_factory_arg_field__field(int n) {
    p('fixture.dart:142:11 Shapeflow_factory_arg_field__field');
    return Shapeflow_factory_arg_field__field._(n);
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_factory_arg_field__field() {
  p('fixture.dart:152:6 flow_factory_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__field(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field__elem {
  final int n;
  Shapeflow_factory_arg_field__elem._(this.n);

  factory Shapeflow_factory_arg_field__elem(int n) {
    p('fixture.dart:168:11 Shapeflow_factory_arg_field__elem');
    return Shapeflow_factory_arg_field__elem._(n);
  }
}

void flow_factory_arg_field__elem() {
  p('fixture.dart:174:6 flow_factory_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__elem(a).n;
  sink(r);
}

class Shapectrl_1__call {
  final int n;
  Shapectrl_1__call._(this.n);

  factory Shapectrl_1__call(int n) {
    p('fixture.dart:189:11 Shapectrl_1__call');
    return Shapectrl_1__call._(n);
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:195:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__call(a).n;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:203:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Shapectrl_1__generic {
  final int n;
  Shapectrl_1__generic._(this.n);

  factory Shapectrl_1__generic(int n) {
    p('fixture.dart:213:11 Shapectrl_1__generic');
    return Shapectrl_1__generic._(n);
  }
}

void ctrl_1__generic() {
  p('fixture.dart:219:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:225:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__generic(a).n;
  sink(r);
}

class Shapectrl_1__file {
  final int n;
  Shapectrl_1__file._(this.n);

  factory Shapectrl_1__file(int n) {
    p('fixture.dart:238:11 Shapectrl_1__file');
    return Shapectrl_1__file._(n);
  }
}

void ctrl_1__file() {
  p('fixture.dart:244:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:250:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Shapectrl_1__closure {
  final int n;
  Shapectrl_1__closure._(this.n);

  factory Shapectrl_1__closure(int n) {
    p('fixture.dart:260:11 Shapectrl_1__closure');
    return Shapectrl_1__closure._(n);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:266:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:269:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Shapectrl_1__iface {
  final int n;
  Shapectrl_1__iface._(this.n);

  factory Shapectrl_1__iface(int n) {
    p('fixture.dart:283:11 Shapectrl_1__iface');
    return Shapectrl_1__iface._(n);
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:294:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__iface(a).n;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Shapectrl_1__field {
  final int n;
  Shapectrl_1__field._(this.n);

  factory Shapectrl_1__field(int n) {
    p('fixture.dart:314:11 Shapectrl_1__field');
    return Shapectrl_1__field._(n);
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:324:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__field(a).n;
  sink(r);
}

class Shapectrl_1__elem {
  final int n;
  Shapectrl_1__elem._(this.n);

  factory Shapectrl_1__elem(int n) {
    p('fixture.dart:340:11 Shapectrl_1__elem');
    return Shapectrl_1__elem._(n);
  }
}

void ctrl_1__elem() {
  p('fixture.dart:346:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__elem(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field__call': flow_factory_arg_field__call, 'flow_factory_arg_field__generic': flow_factory_arg_field__generic, 'flow_factory_arg_field__file': flow_factory_arg_field__file, 'flow_factory_arg_field__pkg': flow_factory_arg_field__pkg, 'flow_factory_arg_field__closure': flow_factory_arg_field__closure, 'flow_factory_arg_field__iface': flow_factory_arg_field__iface, 'flow_factory_arg_field__field': flow_factory_arg_field__field, 'flow_factory_arg_field__elem': flow_factory_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
