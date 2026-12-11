import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

extension type Mtflow_extension_type_arg__call(int n) implements int {
  int doubled() {
    p('fixture.dart:14:7 Mtflow_extension_type_arg__call.doubled');
    return n + n;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__call(a);
  final r = m.doubled();
  sink(r);
}

void flow_extension_type_arg__call() {
  p('fixture.dart:29:6 flow_extension_type_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

extension type Mtflow_extension_type_arg__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:36:7 Mtflow_extension_type_arg__generic.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__generic() {
  p('fixture.dart:42:6 flow_extension_type_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__generic(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg__file(int n) implements int {
  int doubled() {
    p('fixture.dart:59:7 Mtflow_extension_type_arg__file.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__file() {
  p('fixture.dart:65:6 flow_extension_type_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_extension_type_arg__pkg() {
  p('fixture.dart:71:6 flow_extension_type_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

extension type Mtflow_extension_type_arg__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:78:7 Mtflow_extension_type_arg__closure.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__closure() {
  p('fixture.dart:84:6 flow_extension_type_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__closure(a);
    final r = m.doubled();
    sink(r);
  };
  ctxCl();
}

extension type Mtflow_extension_type_arg__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:99:7 Mtflow_extension_type_arg__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:110:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__iface(a);
    final r = m.doubled();
    sink(r);
  }
}

void flow_extension_type_arg__iface() {
  p('fixture.dart:120:6 flow_extension_type_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

extension type Mtflow_extension_type_arg__field(int n) implements int {
  int doubled() {
    p('fixture.dart:128:7 Mtflow_extension_type_arg__field.doubled');
    return n + n;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_type_arg__field() {
  p('fixture.dart:138:6 flow_extension_type_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__field(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:152:7 Mtflow_extension_type_arg__elem.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__elem() {
  p('fixture.dart:158:6 flow_extension_type_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__elem(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__call(int n) implements int {
  int doubled() {
    p('fixture.dart:171:7 Mtctrl_1__call.doubled');
    return n + n;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:177:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__call(a);
  final r = m.doubled();
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:186:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

extension type Mtctrl_1__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:193:7 Mtctrl_1__generic.doubled');
    return n + n;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:199:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:205:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__generic(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__file(int n) implements int {
  int doubled() {
    p('fixture.dart:216:7 Mtctrl_1__file.doubled');
    return n + n;
  }
}

void ctrl_1__file() {
  p('fixture.dart:222:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:228:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

extension type Mtctrl_1__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:235:7 Mtctrl_1__closure.doubled');
    return n + n;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:241:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:244:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__closure(a);
    final r = m.doubled();
    sink(r);
  };
  ctxCl();
}

extension type Mtctrl_1__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:256:7 Mtctrl_1__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:267:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__iface(a);
    final r = m.doubled();
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:277:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

extension type Mtctrl_1__field(int n) implements int {
  int doubled() {
    p('fixture.dart:285:7 Mtctrl_1__field.doubled');
    return n + n;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:295:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__field(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:309:7 Mtctrl_1__elem.doubled');
    return n + n;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:315:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__elem(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg_string__call(String n) implements String {
  String doubled() {
    p('fixture.dart:328:10 Mtflow_extension_type_arg_string__call.doubled');
    return n + n;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:334:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__call(a);
  final r = m.doubled();
  sinkString(r);
}

void flow_extension_type_arg_string__call() {
  p('fixture.dart:343:6 flow_extension_type_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

extension type Mtflow_extension_type_arg_string__generic(String n) implements String {
  String doubled() {
    p('fixture.dart:350:10 Mtflow_extension_type_arg_string__generic.doubled');
    return n + n;
  }
}

void flow_extension_type_arg_string__generic() {
  p('fixture.dart:356:6 flow_extension_type_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:362:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__generic(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtflow_extension_type_arg_string__file(String n) implements String {
  String doubled() {
    p('fixture.dart:373:10 Mtflow_extension_type_arg_string__file.doubled');
    return n + n;
  }
}

void flow_extension_type_arg_string__file() {
  p('fixture.dart:379:6 flow_extension_type_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_extension_type_arg_string__pkg() {
  p('fixture.dart:385:6 flow_extension_type_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

extension type Mtflow_extension_type_arg_string__closure(String n) implements String {
  String doubled() {
    p('fixture.dart:392:10 Mtflow_extension_type_arg_string__closure.doubled');
    return n + n;
  }
}

void flow_extension_type_arg_string__closure() {
  p('fixture.dart:398:6 flow_extension_type_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:401:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final m = Mtflow_extension_type_arg_string__closure(a);
    final r = m.doubled();
    sinkString(r);
  };
  ctxCl();
}

extension type Mtflow_extension_type_arg_string__iface(String n) implements String {
  String doubled() {
    p('fixture.dart:413:10 Mtflow_extension_type_arg_string__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:424:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final m = Mtflow_extension_type_arg_string__iface(a);
    final r = m.doubled();
    sinkString(r);
  }
}

void flow_extension_type_arg_string__iface() {
  p('fixture.dart:434:6 flow_extension_type_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

extension type Mtflow_extension_type_arg_string__field(String n) implements String {
  String doubled() {
    p('fixture.dart:442:10 Mtflow_extension_type_arg_string__field.doubled');
    return n + n;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_extension_type_arg_string__field() {
  p('fixture.dart:452:6 flow_extension_type_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__field(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtflow_extension_type_arg_string__elem(String n) implements String {
  String doubled() {
    p('fixture.dart:466:10 Mtflow_extension_type_arg_string__elem.doubled');
    return n + n;
  }
}

void flow_extension_type_arg_string__elem() {
  p('fixture.dart:472:6 flow_extension_type_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__elem(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtctrl_2__call(String n) implements String {
  String doubled() {
    p('fixture.dart:485:10 Mtctrl_2__call.doubled');
    return n + n;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:491:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__call(a);
  final r = m.doubled();
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:500:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

extension type Mtctrl_2__generic(String n) implements String {
  String doubled() {
    p('fixture.dart:507:10 Mtctrl_2__generic.doubled');
    return n + n;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:513:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:519:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__generic(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtctrl_2__file(String n) implements String {
  String doubled() {
    p('fixture.dart:530:10 Mtctrl_2__file.doubled');
    return n + n;
  }
}

void ctrl_2__file() {
  p('fixture.dart:536:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:542:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

extension type Mtctrl_2__closure(String n) implements String {
  String doubled() {
    p('fixture.dart:549:10 Mtctrl_2__closure.doubled');
    return n + n;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:555:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:558:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final m = Mtctrl_2__closure(a);
    final r = m.doubled();
    sinkString(r);
  };
  ctxCl();
}

extension type Mtctrl_2__iface(String n) implements String {
  String doubled() {
    p('fixture.dart:570:10 Mtctrl_2__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:581:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final m = Mtctrl_2__iface(a);
    final r = m.doubled();
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:591:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

extension type Mtctrl_2__field(String n) implements String {
  String doubled() {
    p('fixture.dart:599:10 Mtctrl_2__field.doubled');
    return n + n;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:609:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__field(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtctrl_2__elem(String n) implements String {
  String doubled() {
    p('fixture.dart:623:10 Mtctrl_2__elem.doubled');
    return n + n;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:629:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__elem(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtflow_extension_type_arg__mixin(int n) implements int {
  int doubled() {
    p('fixture.dart:642:7 Mtflow_extension_type_arg__mixin.doubled');
    return n + n;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:649:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__mixin(a);
    final r = m.doubled();
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_extension_type_arg__mixin() {
  p('fixture.dart:661:6 flow_extension_type_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

extension type Mtctrl_1__mixin(int n) implements int {
  int doubled() {
    p('fixture.dart:669:7 Mtctrl_1__mixin.doubled');
    return n + n;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:676:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__mixin(a);
    final r = m.doubled();
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:688:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

extension type Mtflow_extension_type_arg_string__mixin(String n) implements String {
  String doubled() {
    p('fixture.dart:696:10 Mtflow_extension_type_arg_string__mixin.doubled');
    return n + n;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:703:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final m = Mtflow_extension_type_arg_string__mixin(a);
    final r = m.doubled();
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_extension_type_arg_string__mixin() {
  p('fixture.dart:715:6 flow_extension_type_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

extension type Mtctrl_2__mixin(String n) implements String {
  String doubled() {
    p('fixture.dart:723:10 Mtctrl_2__mixin.doubled');
    return n + n;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:730:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final m = Mtctrl_2__mixin(a);
    final r = m.doubled();
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:742:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_type_arg__call': flow_extension_type_arg__call, 'flow_extension_type_arg__generic': flow_extension_type_arg__generic, 'flow_extension_type_arg__file': flow_extension_type_arg__file, 'flow_extension_type_arg__pkg': flow_extension_type_arg__pkg, 'flow_extension_type_arg__closure': flow_extension_type_arg__closure, 'flow_extension_type_arg__iface': flow_extension_type_arg__iface, 'flow_extension_type_arg__field': flow_extension_type_arg__field, 'flow_extension_type_arg__elem': flow_extension_type_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extension_type_arg_string__call': flow_extension_type_arg_string__call, 'flow_extension_type_arg_string__generic': flow_extension_type_arg_string__generic, 'flow_extension_type_arg_string__file': flow_extension_type_arg_string__file, 'flow_extension_type_arg_string__pkg': flow_extension_type_arg_string__pkg, 'flow_extension_type_arg_string__closure': flow_extension_type_arg_string__closure, 'flow_extension_type_arg_string__iface': flow_extension_type_arg_string__iface, 'flow_extension_type_arg_string__field': flow_extension_type_arg_string__field, 'flow_extension_type_arg_string__elem': flow_extension_type_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_extension_type_arg__mixin': flow_extension_type_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_extension_type_arg_string__mixin': flow_extension_type_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
