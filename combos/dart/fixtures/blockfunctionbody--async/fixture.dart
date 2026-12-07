import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> giveflow_async_return__call(int v) async {
  p('fixture.dart:10:13 giveflow_async_return__call');
  return v;
}

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:15:14 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__call(a);
  sink(r);
}

Future<void> flow_async_return__call() async {
  p('fixture.dart:23:14 flow_async_return__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Future<int> giveflow_async_return__generic(int v) async {
  p('fixture.dart:29:13 giveflow_async_return__generic');
  return v;
}

Future<void> flow_async_return__generic() async {
  p('fixture.dart:34:14 flow_async_return__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:40:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__generic(a);
  sink(r);
}

Future<int> giveflow_async_return__closure(int v) async {
  p('fixture.dart:49:13 giveflow_async_return__closure');
  return v;
}

Future<void> flow_async_return__closure() async {
  p('fixture.dart:54:14 flow_async_return__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__closure(a);
    sink(r);
  };
  await ctxCl();
}

Future<int> giveflow_async_return__iface(int v) async {
  p('fixture.dart:67:13 giveflow_async_return__iface');
  return v;
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:77:16 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__iface(a);
    sink(r);
  }
}

Future<void> flow_async_return__iface() async {
  p('fixture.dart:86:14 flow_async_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

Future<int> giveflow_async_return__field(int v) async {
  p('fixture.dart:93:13 giveflow_async_return__field');
  return v;
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_async_return__field() async {
  p('fixture.dart:102:14 flow_async_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__field(a);
  sink(r);
}

Future<int> giveflow_async_return__elem(int v) async {
  p('fixture.dart:114:13 giveflow_async_return__elem');
  return v;
}

Future<void> flow_async_return__elem() async {
  p('fixture.dart:119:14 flow_async_return__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__elem(a);
  sink(r);
}

Future<int> givectrl_1__call(int v) async {
  p('fixture.dart:130:13 givectrl_1__call');
  return v;
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:135:14 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__call(a);
  sink(r);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:143:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Future<int> givectrl_1__generic(int v) async {
  p('fixture.dart:149:13 givectrl_1__generic');
  return v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:154:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:160:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__generic(a);
  sink(r);
}

Future<int> givectrl_1__closure(int v) async {
  p('fixture.dart:169:13 givectrl_1__closure');
  return v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:174:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:177:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__closure(a);
    sink(r);
  };
  await ctxCl();
}

Future<int> givectrl_1__iface(int v) async {
  p('fixture.dart:187:13 givectrl_1__iface');
  return v;
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:197:16 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__iface(a);
    sink(r);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:206:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

Future<int> givectrl_1__field(int v) async {
  p('fixture.dart:213:13 givectrl_1__field');
  return v;
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:222:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__field(a);
  sink(r);
}

Future<int> givectrl_1__elem(int v) async {
  p('fixture.dart:234:13 givectrl_1__elem');
  return v;
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:239:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__elem(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_return__call': flow_async_return__call, 'flow_async_return__generic': flow_async_return__generic, 'flow_async_return__closure': flow_async_return__closure, 'flow_async_return__iface': flow_async_return__iface, 'flow_async_return__field': flow_async_return__field, 'flow_async_return__elem': flow_async_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
