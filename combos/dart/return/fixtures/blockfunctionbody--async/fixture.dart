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

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:15:13 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__call(a);
  return r;
}

Future<void> flow_async_return__call() async {
  p('fixture.dart:23:14 flow_async_return__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Future<int> giveflow_async_return__generic(int v) async {
  p('fixture.dart:30:13 giveflow_async_return__generic');
  return v;
}

Future<void> flow_async_return__generic() async {
  p('fixture.dart:35:14 flow_async_return__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:42:13 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__generic(a);
  return r;
}

Future<int> giveflow_async_return__closure(int v) async {
  p('fixture.dart:51:13 giveflow_async_return__closure');
  return v;
}

Future<void> flow_async_return__closure() async {
  p('fixture.dart:56:14 flow_async_return__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:59:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__closure(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Future<int> giveflow_async_return__iface(int v) async {
  p('fixture.dart:70:13 giveflow_async_return__iface');
  return v;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:80:15 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__iface(a);
    return r;
  }
}

Future<void> flow_async_return__iface() async {
  p('fixture.dart:89:14 flow_async_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Future<int> giveflow_async_return__field(int v) async {
  p('fixture.dart:97:13 giveflow_async_return__field');
  return v;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:105:16 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__field(a);
    this.f = r;
  }
}

Future<void> flow_async_return__field() async {
  p('fixture.dart:114:14 flow_async_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Future<int> giveflow_async_return__elem(int v) async {
  p('fixture.dart:123:13 giveflow_async_return__elem');
  return v;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:128:19 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__elem(a);
  return <int>[r];
}

Future<void> flow_async_return__elem() async {
  p('fixture.dart:136:14 flow_async_return__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Future<int> givectrl_1__call(int v) async {
  p('fixture.dart:144:13 givectrl_1__call');
  return v;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:149:13 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__call(a);
  return r;
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:157:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Future<int> givectrl_1__generic(int v) async {
  p('fixture.dart:164:13 givectrl_1__generic');
  return v;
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
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__generic(a);
  return r;
}

Future<int> givectrl_1__closure(int v) async {
  p('fixture.dart:185:13 givectrl_1__closure');
  return v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:190:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:193:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__closure(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Future<int> givectrl_1__iface(int v) async {
  p('fixture.dart:204:13 givectrl_1__iface');
  return v;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:214:15 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__iface(a);
    return r;
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:223:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Future<int> givectrl_1__field(int v) async {
  p('fixture.dart:231:13 givectrl_1__field');
  return v;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:239:16 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__field(a);
    this.f = r;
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

Future<int> givectrl_1__elem(int v) async {
  p('fixture.dart:257:13 givectrl_1__elem');
  return v;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:262:19 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__elem(a);
  return <int>[r];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:270:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_return__call': flow_async_return__call, 'flow_async_return__generic': flow_async_return__generic, 'flow_async_return__closure': flow_async_return__closure, 'flow_async_return__iface': flow_async_return__iface, 'flow_async_return__field': flow_async_return__field, 'flow_async_return__elem': flow_async_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
