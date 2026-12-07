import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Lvflow_enum_method_arg__call {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__call(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:21:7 Lvflow_enum_method_arg__call.bump');
    return rank + by;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:27:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__call.low;
  final r = l.bump(a);
  sink(r);
}

void flow_enum_method_arg__call() {
  p('fixture.dart:36:6 flow_enum_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

enum Lvflow_enum_method_arg__generic {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__generic(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:50:7 Lvflow_enum_method_arg__generic.bump');
    return rank + by;
  }
}

void flow_enum_method_arg__generic() {
  p('fixture.dart:56:6 flow_enum_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:62:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__generic.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvflow_enum_method_arg__file {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__file(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:80:7 Lvflow_enum_method_arg__file.bump');
    return rank + by;
  }
}

void flow_enum_method_arg__file() {
  p('fixture.dart:86:6 flow_enum_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_enum_method_arg__pkg() {
  p('fixture.dart:92:6 flow_enum_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

enum Lvflow_enum_method_arg__closure {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__closure(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:106:7 Lvflow_enum_method_arg__closure.bump');
    return rank + by;
  }
}

void flow_enum_method_arg__closure() {
  p('fixture.dart:112:6 flow_enum_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:115:17 func-lit');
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
    p('fixture.dart:134:7 Lvflow_enum_method_arg__iface.bump');
    return rank + by;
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
    final l = Lvflow_enum_method_arg__iface.low;
    final r = l.bump(a);
    sink(r);
  }
}

void flow_enum_method_arg__iface() {
  p('fixture.dart:155:6 flow_enum_method_arg__iface');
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
    p('fixture.dart:170:7 Lvflow_enum_method_arg__field.bump');
    return rank + by;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_enum_method_arg__field() {
  p('fixture.dart:180:6 flow_enum_method_arg__field');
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
    p('fixture.dart:201:7 Lvflow_enum_method_arg__elem.bump');
    return rank + by;
  }
}

void flow_enum_method_arg__elem() {
  p('fixture.dart:207:6 flow_enum_method_arg__elem');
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
    p('fixture.dart:227:7 Lvctrl_1__call.bump');
    return rank + by;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:233:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__call.low;
  final r = l.bump(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:242:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

enum Lvctrl_1__generic {
  low(0),
  high(-5);

  const Lvctrl_1__generic(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:256:7 Lvctrl_1__generic.bump');
    return rank + by;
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
  final l = Lvctrl_1__generic.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvctrl_1__file {
  low(0),
  high(-5);

  const Lvctrl_1__file(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:286:7 Lvctrl_1__file.bump');
    return rank + by;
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

enum Lvctrl_1__closure {
  low(0),
  high(-5);

  const Lvctrl_1__closure(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:312:7 Lvctrl_1__closure.bump');
    return rank + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:318:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:321:17 func-lit');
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
    p('fixture.dart:340:7 Lvctrl_1__iface.bump');
    return rank + by;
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
    final l = Lvctrl_1__iface.low;
    final r = l.bump(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:361:6 ctrl_1__iface');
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
    p('fixture.dart:376:7 Lvctrl_1__field.bump');
    return rank + by;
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
    p('fixture.dart:407:7 Lvctrl_1__elem.bump');
    return rank + by;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:413:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__elem.low;
  final r = l.bump(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg__call': flow_enum_method_arg__call, 'flow_enum_method_arg__generic': flow_enum_method_arg__generic, 'flow_enum_method_arg__file': flow_enum_method_arg__file, 'flow_enum_method_arg__pkg': flow_enum_method_arg__pkg, 'flow_enum_method_arg__closure': flow_enum_method_arg__closure, 'flow_enum_method_arg__iface': flow_enum_method_arg__iface, 'flow_enum_method_arg__field': flow_enum_method_arg__field, 'flow_enum_method_arg__elem': flow_enum_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
