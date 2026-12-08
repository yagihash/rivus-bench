import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genvflow_await_for_elem__call(int v) async* {
  p('fixture.dart:10:13 genvflow_await_for_elem__call');
  yield v;
}

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:15:13 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__call(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__call() async {
  p('fixture.dart:23:14 flow_await_for_elem__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__generic(int v) async* {
  p('fixture.dart:30:13 genvflow_await_for_elem__generic');
  yield v;
}

Future<void> flow_await_for_elem__generic() async {
  p('fixture.dart:35:14 flow_await_for_elem__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:42:13 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__generic(a)) x];
  return l[0];
}

Stream<int> genvflow_await_for_elem__closure(int v) async* {
  p('fixture.dart:51:13 genvflow_await_for_elem__closure');
  yield v;
}

Future<void> flow_await_for_elem__closure() async {
  p('fixture.dart:56:14 flow_await_for_elem__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:59:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__closure(a)) x];
    return l[0];
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__iface(int v) async* {
  p('fixture.dart:70:13 genvflow_await_for_elem__iface');
  yield v;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:80:15 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__iface(a)) x];
    return l[0];
  }
}

Future<void> flow_await_for_elem__iface() async {
  p('fixture.dart:89:14 flow_await_for_elem__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genvflow_await_for_elem__field(int v) async* {
  p('fixture.dart:97:13 genvflow_await_for_elem__field');
  yield v;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:105:16 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__field(a)) x];
    this.f = l[0];
  }
}

Future<void> flow_await_for_elem__field() async {
  p('fixture.dart:114:14 flow_await_for_elem__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__elem(int v) async* {
  p('fixture.dart:123:13 genvflow_await_for_elem__elem');
  yield v;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:128:19 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__elem(a)) x];
  return <int>[l[0]];
}

Future<void> flow_await_for_elem__elem() async {
  p('fixture.dart:136:14 flow_await_for_elem__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genvctrl_1__call(int v) async* {
  p('fixture.dart:144:13 genvctrl_1__call');
  yield v;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:149:13 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__call(a)) x];
  return l[0];
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:157:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Stream<int> genvctrl_1__generic(int v) async* {
  p('fixture.dart:164:13 genvctrl_1__generic');
  yield v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:169:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:176:13 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__generic(a)) x];
  return l[0];
}

Stream<int> genvctrl_1__closure(int v) async* {
  p('fixture.dart:185:13 genvctrl_1__closure');
  yield v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:190:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:193:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__closure(a)) x];
    return l[0];
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> genvctrl_1__iface(int v) async* {
  p('fixture.dart:204:13 genvctrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:214:15 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__iface(a)) x];
    return l[0];
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:223:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genvctrl_1__field(int v) async* {
  p('fixture.dart:231:13 genvctrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:239:16 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__field(a)) x];
    this.f = l[0];
  }
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:248:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genvctrl_1__elem(int v) async* {
  p('fixture.dart:257:13 genvctrl_1__elem');
  yield v;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:262:19 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__elem(a)) x];
  return <int>[l[0]];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:270:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__call': flow_await_for_elem__call, 'flow_await_for_elem__generic': flow_await_for_elem__generic, 'flow_await_for_elem__closure': flow_await_for_elem__closure, 'flow_await_for_elem__iface': flow_await_for_elem__iface, 'flow_await_for_elem__field': flow_await_for_elem__field, 'flow_await_for_elem__elem': flow_await_for_elem__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
