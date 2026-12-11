import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Tagflow_to_string__call {
  final int n;
  Tagflow_to_string__call(this.n);
  @override
  String toString() {
    p('fixture.dart:17:10 Tagflow_to_string__call.toString');
    return 'tag$n';
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:23:5 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

void flow_to_string__call() {
  p('fixture.dart:34:6 flow_to_string__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Tagflow_to_string__generic {
  final int n;
  Tagflow_to_string__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:45:10 Tagflow_to_string__generic.toString');
    return 'tag$n';
  }
}

void flow_to_string__generic() {
  p('fixture.dart:51:6 flow_to_string__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:58:5 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

class Tagflow_to_string__file {
  final int n;
  Tagflow_to_string__file(this.n);
  @override
  String toString() {
    p('fixture.dart:74:10 Tagflow_to_string__file.toString');
    return 'tag$n';
  }
}

void flow_to_string__file() {
  p('fixture.dart:80:6 flow_to_string__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_to_string__pkg() {
  p('fixture.dart:87:6 flow_to_string__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

class Tagflow_to_string__closure {
  final int n;
  Tagflow_to_string__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:98:10 Tagflow_to_string__closure.toString');
    return 'tag$n';
  }
}

void flow_to_string__closure() {
  p('fixture.dart:104:6 flow_to_string__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:107:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Tagflow_to_string__iface {
  final int n;
  Tagflow_to_string__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:125:10 Tagflow_to_string__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:136:7 CtxImplI.run');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

void flow_to_string__iface() {
  p('fixture.dart:148:6 flow_to_string__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Tagflow_to_string__field {
  final int n;
  Tagflow_to_string__field(this.n);
  @override
  String toString() {
    p('fixture.dart:160:10 Tagflow_to_string__field.toString');
    return 'tag$n';
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:169:8 CtxBoxI.run');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__field(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    this.f = r;
  }
}

void flow_to_string__field() {
  p('fixture.dart:181:6 flow_to_string__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Tagflow_to_string__elem {
  final int n;
  Tagflow_to_string__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:194:10 Tagflow_to_string__elem.toString');
    return 'tag$n';
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:200:11 ctxElemI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return <int>[r];
}

void flow_to_string__elem() {
  p('fixture.dart:211:6 flow_to_string__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Tagctrl_1__call {
  final int n;
  Tagctrl_1__call(this.n);
  @override
  String toString() {
    p('fixture.dart:223:10 Tagctrl_1__call.toString');
    return 'tag$n';
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:229:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:240:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Tagctrl_1__generic {
  final int n;
  Tagctrl_1__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:251:10 Tagctrl_1__generic.toString');
    return 'tag$n';
  }
}

void ctrl_1__generic() {
  p('fixture.dart:257:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:264:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

class Tagctrl_1__file {
  final int n;
  Tagctrl_1__file(this.n);
  @override
  String toString() {
    p('fixture.dart:280:10 Tagctrl_1__file.toString');
    return 'tag$n';
  }
}

void ctrl_1__file() {
  p('fixture.dart:286:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:293:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Tagctrl_1__closure {
  final int n;
  Tagctrl_1__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:304:10 Tagctrl_1__closure.toString');
    return 'tag$n';
  }
}

void ctrl_1__closure() {
  p('fixture.dart:310:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:313:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Tagctrl_1__iface {
  final int n;
  Tagctrl_1__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:331:10 Tagctrl_1__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:342:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:354:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Tagctrl_1__field {
  final int n;
  Tagctrl_1__field(this.n);
  @override
  String toString() {
    p('fixture.dart:366:10 Tagctrl_1__field.toString');
    return 'tag$n';
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:375:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__field(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:387:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Tagctrl_1__elem {
  final int n;
  Tagctrl_1__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:400:10 Tagctrl_1__elem.toString');
    return 'tag$n';
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:406:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:417:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Tagflow_to_string__mixin {
  final int n;
  Tagflow_to_string__mixin(this.n);
  @override
  String toString() {
    p('fixture.dart:429:10 Tagflow_to_string__mixin.toString');
    return 'tag$n';
  }
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:436:7 CtxMixinI.run');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__mixin(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_to_string__mixin() {
  p('fixture.dart:450:6 flow_to_string__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Tagctrl_1__mixin {
  final int n;
  Tagctrl_1__mixin(this.n);
  @override
  String toString() {
    p('fixture.dart:462:10 Tagctrl_1__mixin.toString');
    return 'tag$n';
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:469:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__mixin(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:483:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__call': flow_to_string__call, 'flow_to_string__generic': flow_to_string__generic, 'flow_to_string__file': flow_to_string__file, 'flow_to_string__pkg': flow_to_string__pkg, 'flow_to_string__closure': flow_to_string__closure, 'flow_to_string__iface': flow_to_string__iface, 'flow_to_string__field': flow_to_string__field, 'flow_to_string__elem': flow_to_string__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_to_string__mixin': flow_to_string__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
