import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:10:13 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> flow_await_future_value__call() async {
  p('fixture.dart:18:14 flow_await_future_value__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Future<void> flow_await_future_value__generic() async {
  p('fixture.dart:25:14 flow_await_future_value__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:32:13 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> flow_await_future_value__closure() async {
  p('fixture.dart:41:14 flow_await_future_value__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:44:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:60:15 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    return r;
  }
}

Future<void> flow_await_future_value__iface() async {
  p('fixture.dart:69:14 flow_await_future_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:80:16 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    this.f = r;
  }
}

Future<void> flow_await_future_value__field() async {
  p('fixture.dart:89:14 flow_await_future_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:98:19 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  return <int>[r];
}

Future<void> flow_await_future_value__elem() async {
  p('fixture.dart:106:14 flow_await_future_value__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:114:13 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:122:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:129:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:136:13 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:145:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:148:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:164:15 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    return r;
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:173:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:184:16 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    this.f = r;
  }
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:193:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:202:19 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  return <int>[r];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:210:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_future_value__call': flow_await_future_value__call, 'flow_await_future_value__generic': flow_await_future_value__generic, 'flow_await_future_value__closure': flow_await_future_value__closure, 'flow_await_future_value__iface': flow_await_future_value__iface, 'flow_await_future_value__field': flow_await_future_value__field, 'flow_await_future_value__elem': flow_await_future_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
