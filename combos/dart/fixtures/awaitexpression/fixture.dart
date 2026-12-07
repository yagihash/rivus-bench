import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:10:14 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__call() async {
  p('fixture.dart:18:14 flow_await_future_value__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Future<void> flow_await_future_value__generic() async {
  p('fixture.dart:24:14 flow_await_future_value__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:30:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__closure() async {
  p('fixture.dart:39:14 flow_await_future_value__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:42:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    sink(r);
  };
  await ctxCl();
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:57:16 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> flow_await_future_value__iface() async {
  p('fixture.dart:66:14 flow_await_future_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_await_future_value__field() async {
  p('fixture.dart:77:14 flow_await_future_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__elem() async {
  p('fixture.dart:89:14 flow_await_future_value__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:108:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:114:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:120:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:129:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:132:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    sink(r);
  };
  await ctxCl();
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:147:16 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:156:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:167:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:179:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_future_value__call': flow_await_future_value__call, 'flow_await_future_value__generic': flow_await_future_value__generic, 'flow_await_future_value__closure': flow_await_future_value__closure, 'flow_await_future_value__iface': flow_await_future_value__iface, 'flow_await_future_value__field': flow_await_future_value__field, 'flow_await_future_value__elem': flow_await_future_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
