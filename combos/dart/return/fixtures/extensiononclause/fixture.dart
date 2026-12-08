import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bqflow_extension_on_sub_method_arg__call {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__call extends Bqflow_extension_on_sub_method_arg__call {}

extension SqExtflow_extension_on_sub_method_arg__call on Sqflow_extension_on_sub_method_arg__call {
  int addSub(int by) {
    p('fixture.dart:17:7 SqExtflow_extension_on_sub_method_arg__call.addSub');
    return v + by;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:23:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__call();
  final r = s.addSub(a);
  return r;
}

void flow_extension_on_sub_method_arg__call() {
  p('fixture.dart:32:6 flow_extension_on_sub_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bqflow_extension_on_sub_method_arg__generic {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__generic extends Bqflow_extension_on_sub_method_arg__generic {}

extension SqExtflow_extension_on_sub_method_arg__generic on Sqflow_extension_on_sub_method_arg__generic {
  int addSub(int by) {
    p('fixture.dart:46:7 SqExtflow_extension_on_sub_method_arg__generic.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__generic() {
  p('fixture.dart:52:6 flow_extension_on_sub_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__generic();
  final r = s.addSub(a);
  return r;
}

class Bqflow_extension_on_sub_method_arg__closure {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__closure extends Bqflow_extension_on_sub_method_arg__closure {}

extension SqExtflow_extension_on_sub_method_arg__closure on Sqflow_extension_on_sub_method_arg__closure {
  int addSub(int by) {
    p('fixture.dart:76:7 SqExtflow_extension_on_sub_method_arg__closure.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__closure() {
  p('fixture.dart:82:6 flow_extension_on_sub_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:85:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__closure();
    final r = s.addSub(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bqflow_extension_on_sub_method_arg__iface {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__iface extends Bqflow_extension_on_sub_method_arg__iface {}

extension SqExtflow_extension_on_sub_method_arg__iface on Sqflow_extension_on_sub_method_arg__iface {
  int addSub(int by) {
    p('fixture.dart:104:7 SqExtflow_extension_on_sub_method_arg__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:115:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__iface();
    final r = s.addSub(a);
    return r;
  }
}

void flow_extension_on_sub_method_arg__iface() {
  p('fixture.dart:125:6 flow_extension_on_sub_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bqflow_extension_on_sub_method_arg__field {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__field extends Bqflow_extension_on_sub_method_arg__field {}

extension SqExtflow_extension_on_sub_method_arg__field on Sqflow_extension_on_sub_method_arg__field {
  int addSub(int by) {
    p('fixture.dart:140:7 SqExtflow_extension_on_sub_method_arg__field.addSub');
    return v + by;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:149:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__field();
    final r = s.addSub(a);
    this.f = r;
  }
}

void flow_extension_on_sub_method_arg__field() {
  p('fixture.dart:159:6 flow_extension_on_sub_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bqflow_extension_on_sub_method_arg__elem {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__elem extends Bqflow_extension_on_sub_method_arg__elem {}

extension SqExtflow_extension_on_sub_method_arg__elem on Sqflow_extension_on_sub_method_arg__elem {
  int addSub(int by) {
    p('fixture.dart:175:7 SqExtflow_extension_on_sub_method_arg__elem.addSub');
    return v + by;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:181:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__elem();
  final r = s.addSub(a);
  return <int>[r];
}

void flow_extension_on_sub_method_arg__elem() {
  p('fixture.dart:190:6 flow_extension_on_sub_method_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bqctrl_1__call {
  int v = 0;
}

class Sqctrl_1__call extends Bqctrl_1__call {}

extension SqExtctrl_1__call on Sqctrl_1__call {
  int addSub(int by) {
    p('fixture.dart:205:7 SqExtctrl_1__call.addSub');
    return v + by;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:211:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__call();
  final r = s.addSub(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:220:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bqctrl_1__generic {
  int v = 0;
}

class Sqctrl_1__generic extends Bqctrl_1__generic {}

extension SqExtctrl_1__generic on Sqctrl_1__generic {
  int addSub(int by) {
    p('fixture.dart:234:7 SqExtctrl_1__generic.addSub');
    return v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:240:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:247:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__generic();
  final r = s.addSub(a);
  return r;
}

class Bqctrl_1__closure {
  int v = 0;
}

class Sqctrl_1__closure extends Bqctrl_1__closure {}

extension SqExtctrl_1__closure on Sqctrl_1__closure {
  int addSub(int by) {
    p('fixture.dart:264:7 SqExtctrl_1__closure.addSub');
    return v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:270:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:273:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__closure();
    final r = s.addSub(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bqctrl_1__iface {
  int v = 0;
}

class Sqctrl_1__iface extends Bqctrl_1__iface {}

extension SqExtctrl_1__iface on Sqctrl_1__iface {
  int addSub(int by) {
    p('fixture.dart:292:7 SqExtctrl_1__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:303:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__iface();
    final r = s.addSub(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:313:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bqctrl_1__field {
  int v = 0;
}

class Sqctrl_1__field extends Bqctrl_1__field {}

extension SqExtctrl_1__field on Sqctrl_1__field {
  int addSub(int by) {
    p('fixture.dart:328:7 SqExtctrl_1__field.addSub');
    return v + by;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:337:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__field();
    final r = s.addSub(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:347:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bqctrl_1__elem {
  int v = 0;
}

class Sqctrl_1__elem extends Bqctrl_1__elem {}

extension SqExtctrl_1__elem on Sqctrl_1__elem {
  int addSub(int by) {
    p('fixture.dart:363:7 SqExtctrl_1__elem.addSub');
    return v + by;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:369:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__elem();
  final r = s.addSub(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:378:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__call': flow_extension_on_sub_method_arg__call, 'flow_extension_on_sub_method_arg__generic': flow_extension_on_sub_method_arg__generic, 'flow_extension_on_sub_method_arg__closure': flow_extension_on_sub_method_arg__closure, 'flow_extension_on_sub_method_arg__iface': flow_extension_on_sub_method_arg__iface, 'flow_extension_on_sub_method_arg__field': flow_extension_on_sub_method_arg__field, 'flow_extension_on_sub_method_arg__elem': flow_extension_on_sub_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
