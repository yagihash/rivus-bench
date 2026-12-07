import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Lvflow_enum_method_arg__call {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__call(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:18:7 Lvflow_enum_method_arg__call.bump');
    return rank + by;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:24:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__call.low;
  final r = l.bump(a);
  sink(r);
}

void flow_enum_method_arg__call() {
  p('fixture.dart:33:6 flow_enum_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

enum Lvflow_enum_method_arg__generic {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__generic(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:47:7 Lvflow_enum_method_arg__generic.bump');
    return rank + by;
  }
}

void flow_enum_method_arg__generic() {
  p('fixture.dart:53:6 flow_enum_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__generic.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvflow_enum_method_arg__closure {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__closure(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:77:7 Lvflow_enum_method_arg__closure.bump');
    return rank + by;
  }
}

void flow_enum_method_arg__closure() {
  p('fixture.dart:83:6 flow_enum_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:86:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final l = Lvflow_enum_method_arg__closure.low;
    final r = l.bump(a);
    sink(r);
  };
  ctxCl();
}

enum Lvflow_enum_method_arg__iface {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__iface(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:105:7 Lvflow_enum_method_arg__iface.bump');
    return rank + by;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:116:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final l = Lvflow_enum_method_arg__iface.low;
    final r = l.bump(a);
    sink(r);
  }
}

void flow_enum_method_arg__iface() {
  p('fixture.dart:126:6 flow_enum_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

enum Lvflow_enum_method_arg__field {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__field(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:141:7 Lvflow_enum_method_arg__field.bump');
    return rank + by;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_enum_method_arg__field() {
  p('fixture.dart:151:6 flow_enum_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__field.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvflow_enum_method_arg__elem {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__elem(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:172:7 Lvflow_enum_method_arg__elem.bump');
    return rank + by;
  }
}

void flow_enum_method_arg__elem() {
  p('fixture.dart:178:6 flow_enum_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__elem.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvctrl_1__call {
  low(0),
  high(-5);

  const Lvctrl_1__call(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:198:7 Lvctrl_1__call.bump');
    return rank + by;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:204:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__call.low;
  final r = l.bump(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:213:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

enum Lvctrl_1__generic {
  low(0),
  high(-5);

  const Lvctrl_1__generic(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:227:7 Lvctrl_1__generic.bump');
    return rank + by;
  }
}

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
  final l = Lvctrl_1__generic.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvctrl_1__closure {
  low(0),
  high(-5);

  const Lvctrl_1__closure(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:257:7 Lvctrl_1__closure.bump');
    return rank + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:263:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:266:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final l = Lvctrl_1__closure.low;
    final r = l.bump(a);
    sink(r);
  };
  ctxCl();
}

enum Lvctrl_1__iface {
  low(0),
  high(-5);

  const Lvctrl_1__iface(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:285:7 Lvctrl_1__iface.bump');
    return rank + by;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:296:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final l = Lvctrl_1__iface.low;
    final r = l.bump(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:306:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

enum Lvctrl_1__field {
  low(0),
  high(-5);

  const Lvctrl_1__field(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:321:7 Lvctrl_1__field.bump');
    return rank + by;
  }
}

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
  final l = Lvctrl_1__field.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvctrl_1__elem {
  low(0),
  high(-5);

  const Lvctrl_1__elem(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:352:7 Lvctrl_1__elem.bump');
    return rank + by;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:358:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__elem.low;
  final r = l.bump(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg__call': flow_enum_method_arg__call, 'flow_enum_method_arg__generic': flow_enum_method_arg__generic, 'flow_enum_method_arg__closure': flow_enum_method_arg__closure, 'flow_enum_method_arg__iface': flow_enum_method_arg__iface, 'flow_enum_method_arg__field': flow_enum_method_arg__field, 'flow_enum_method_arg__elem': flow_enum_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
