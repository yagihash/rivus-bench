import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bqflow_extension_on_sub_method_arg__call {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__call extends Bqflow_extension_on_sub_method_arg__call {}

extension SqExtflow_extension_on_sub_method_arg__call on Sqflow_extension_on_sub_method_arg__call {
  int addSub(int by) {
    p('fixture.dart:20:7 SqExtflow_extension_on_sub_method_arg__call.addSub');
    return v + by;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:26:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__call();
  final r = s.addSub(a);
  sink(r);
}

void flow_extension_on_sub_method_arg__call() {
  p('fixture.dart:35:6 flow_extension_on_sub_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bqflow_extension_on_sub_method_arg__generic {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__generic extends Bqflow_extension_on_sub_method_arg__generic {}

extension SqExtflow_extension_on_sub_method_arg__generic on Sqflow_extension_on_sub_method_arg__generic {
  int addSub(int by) {
    p('fixture.dart:48:7 SqExtflow_extension_on_sub_method_arg__generic.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__generic() {
  p('fixture.dart:54:6 flow_extension_on_sub_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:60:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__generic();
  final r = s.addSub(a);
  sink(r);
}

class Bqflow_extension_on_sub_method_arg__file {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__file extends Bqflow_extension_on_sub_method_arg__file {}

extension SqExtflow_extension_on_sub_method_arg__file on Sqflow_extension_on_sub_method_arg__file {
  int addSub(int by) {
    p('fixture.dart:77:7 SqExtflow_extension_on_sub_method_arg__file.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__file() {
  p('fixture.dart:83:6 flow_extension_on_sub_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_extension_on_sub_method_arg__pkg() {
  p('fixture.dart:89:6 flow_extension_on_sub_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bqflow_extension_on_sub_method_arg__closure {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__closure extends Bqflow_extension_on_sub_method_arg__closure {}

extension SqExtflow_extension_on_sub_method_arg__closure on Sqflow_extension_on_sub_method_arg__closure {
  int addSub(int by) {
    p('fixture.dart:102:7 SqExtflow_extension_on_sub_method_arg__closure.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__closure() {
  p('fixture.dart:108:6 flow_extension_on_sub_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:111:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__closure();
    final r = s.addSub(a);
    sink(r);
  };
  ctxCl();
}

class Bqflow_extension_on_sub_method_arg__iface {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__iface extends Bqflow_extension_on_sub_method_arg__iface {}

extension SqExtflow_extension_on_sub_method_arg__iface on Sqflow_extension_on_sub_method_arg__iface {
  int addSub(int by) {
    p('fixture.dart:129:7 SqExtflow_extension_on_sub_method_arg__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:140:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__iface();
    final r = s.addSub(a);
    sink(r);
  }
}

void flow_extension_on_sub_method_arg__iface() {
  p('fixture.dart:150:6 flow_extension_on_sub_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bqflow_extension_on_sub_method_arg__field {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__field extends Bqflow_extension_on_sub_method_arg__field {}

extension SqExtflow_extension_on_sub_method_arg__field on Sqflow_extension_on_sub_method_arg__field {
  int addSub(int by) {
    p('fixture.dart:164:7 SqExtflow_extension_on_sub_method_arg__field.addSub');
    return v + by;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_on_sub_method_arg__field() {
  p('fixture.dart:174:6 flow_extension_on_sub_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__field();
  final r = s.addSub(a);
  sink(r);
}

class Bqflow_extension_on_sub_method_arg__elem {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__elem extends Bqflow_extension_on_sub_method_arg__elem {}

extension SqExtflow_extension_on_sub_method_arg__elem on Sqflow_extension_on_sub_method_arg__elem {
  int addSub(int by) {
    p('fixture.dart:194:7 SqExtflow_extension_on_sub_method_arg__elem.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__elem() {
  p('fixture.dart:200:6 flow_extension_on_sub_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__elem();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__call {
  int v = 0;
}

class Sqctrl_1__call extends Bqctrl_1__call {}

extension SqExtctrl_1__call on Sqctrl_1__call {
  int addSub(int by) {
    p('fixture.dart:219:7 SqExtctrl_1__call.addSub');
    return v + by;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:225:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__call();
  final r = s.addSub(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:234:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bqctrl_1__generic {
  int v = 0;
}

class Sqctrl_1__generic extends Bqctrl_1__generic {}

extension SqExtctrl_1__generic on Sqctrl_1__generic {
  int addSub(int by) {
    p('fixture.dart:247:7 SqExtctrl_1__generic.addSub');
    return v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:253:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:259:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__generic();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__file {
  int v = 0;
}

class Sqctrl_1__file extends Bqctrl_1__file {}

extension SqExtctrl_1__file on Sqctrl_1__file {
  int addSub(int by) {
    p('fixture.dart:276:7 SqExtctrl_1__file.addSub');
    return v + by;
  }
}

void ctrl_1__file() {
  p('fixture.dart:282:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:288:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Bqctrl_1__closure {
  int v = 0;
}

class Sqctrl_1__closure extends Bqctrl_1__closure {}

extension SqExtctrl_1__closure on Sqctrl_1__closure {
  int addSub(int by) {
    p('fixture.dart:301:7 SqExtctrl_1__closure.addSub');
    return v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:307:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:310:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__closure();
    final r = s.addSub(a);
    sink(r);
  };
  ctxCl();
}

class Bqctrl_1__iface {
  int v = 0;
}

class Sqctrl_1__iface extends Bqctrl_1__iface {}

extension SqExtctrl_1__iface on Sqctrl_1__iface {
  int addSub(int by) {
    p('fixture.dart:328:7 SqExtctrl_1__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:339:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__iface();
    final r = s.addSub(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:349:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bqctrl_1__field {
  int v = 0;
}

class Sqctrl_1__field extends Bqctrl_1__field {}

extension SqExtctrl_1__field on Sqctrl_1__field {
  int addSub(int by) {
    p('fixture.dart:363:7 SqExtctrl_1__field.addSub');
    return v + by;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:373:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__field();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__elem {
  int v = 0;
}

class Sqctrl_1__elem extends Bqctrl_1__elem {}

extension SqExtctrl_1__elem on Sqctrl_1__elem {
  int addSub(int by) {
    p('fixture.dart:393:7 SqExtctrl_1__elem.addSub');
    return v + by;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:399:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__elem();
  final r = s.addSub(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__call': flow_extension_on_sub_method_arg__call, 'flow_extension_on_sub_method_arg__generic': flow_extension_on_sub_method_arg__generic, 'flow_extension_on_sub_method_arg__file': flow_extension_on_sub_method_arg__file, 'flow_extension_on_sub_method_arg__pkg': flow_extension_on_sub_method_arg__pkg, 'flow_extension_on_sub_method_arg__closure': flow_extension_on_sub_method_arg__closure, 'flow_extension_on_sub_method_arg__iface': flow_extension_on_sub_method_arg__iface, 'flow_extension_on_sub_method_arg__field': flow_extension_on_sub_method_arg__field, 'flow_extension_on_sub_method_arg__elem': flow_extension_on_sub_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
