import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genvflow_await_for_elem__call(int v) async* {
  p('fixture.dart:13:13 genvflow_await_for_elem__call');
  yield v;
}

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__call(a)) x];
  sink(l[0]);
}

Future<void> flow_await_for_elem__call() async {
  p('fixture.dart:26:14 flow_await_for_elem__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Stream<int> genvflow_await_for_elem__generic(int v) async* {
  p('fixture.dart:32:13 genvflow_await_for_elem__generic');
  yield v;
}

Future<void> flow_await_for_elem__generic() async {
  p('fixture.dart:37:14 flow_await_for_elem__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:43:14 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__generic(a)) x];
  sink(l[0]);
}

Stream<int> genvflow_await_for_elem__file(int v) async* {
  p('fixture.dart:52:13 genvflow_await_for_elem__file');
  yield v;
}

Future<void> flow_await_for_elem__file() async {
  p('fixture.dart:57:14 flow_await_for_elem__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_await_for_elem__pkg() async {
  p('fixture.dart:63:14 flow_await_for_elem__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Stream<int> genvflow_await_for_elem__closure(int v) async* {
  p('fixture.dart:69:13 genvflow_await_for_elem__closure');
  yield v;
}

Future<void> flow_await_for_elem__closure() async {
  p('fixture.dart:74:14 flow_await_for_elem__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:77:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__closure(a)) x];
    sink(l[0]);
  };
  await ctxCl();
}

Stream<int> genvflow_await_for_elem__iface(int v) async* {
  p('fixture.dart:87:13 genvflow_await_for_elem__iface');
  yield v;
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:97:16 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__iface(a)) x];
    sink(l[0]);
  }
}

Future<void> flow_await_for_elem__iface() async {
  p('fixture.dart:106:14 flow_await_for_elem__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

Stream<int> genvflow_await_for_elem__field(int v) async* {
  p('fixture.dart:113:13 genvflow_await_for_elem__field');
  yield v;
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_await_for_elem__field() async {
  p('fixture.dart:122:14 flow_await_for_elem__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__field(a)) x];
  sink(l[0]);
}

Stream<int> genvflow_await_for_elem__elem(int v) async* {
  p('fixture.dart:134:13 genvflow_await_for_elem__elem');
  yield v;
}

Future<void> flow_await_for_elem__elem() async {
  p('fixture.dart:139:14 flow_await_for_elem__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__elem(a)) x];
  sink(l[0]);
}

Stream<int> genvctrl_1__call(int v) async* {
  p('fixture.dart:150:13 genvctrl_1__call');
  yield v;
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__call(a)) x];
  sink(l[0]);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:163:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Stream<int> genvctrl_1__generic(int v) async* {
  p('fixture.dart:169:13 genvctrl_1__generic');
  yield v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:174:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:180:14 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__generic(a)) x];
  sink(l[0]);
}

Stream<int> genvctrl_1__file(int v) async* {
  p('fixture.dart:189:13 genvctrl_1__file');
  yield v;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:194:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:200:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Stream<int> genvctrl_1__closure(int v) async* {
  p('fixture.dart:206:13 genvctrl_1__closure');
  yield v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:211:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:214:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__closure(a)) x];
    sink(l[0]);
  };
  await ctxCl();
}

Stream<int> genvctrl_1__iface(int v) async* {
  p('fixture.dart:224:13 genvctrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:234:16 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__iface(a)) x];
    sink(l[0]);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:243:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

Stream<int> genvctrl_1__field(int v) async* {
  p('fixture.dart:250:13 genvctrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:259:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__field(a)) x];
  sink(l[0]);
}

Stream<int> genvctrl_1__elem(int v) async* {
  p('fixture.dart:271:13 genvctrl_1__elem');
  yield v;
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:276:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__elem(a)) x];
  sink(l[0]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__call': flow_await_for_elem__call, 'flow_await_for_elem__generic': flow_await_for_elem__generic, 'flow_await_for_elem__file': flow_await_for_elem__file, 'flow_await_for_elem__pkg': flow_await_for_elem__pkg, 'flow_await_for_elem__closure': flow_await_for_elem__closure, 'flow_await_for_elem__iface': flow_await_for_elem__iface, 'flow_await_for_elem__field': flow_await_for_elem__field, 'flow_await_for_elem__elem': flow_await_for_elem__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
