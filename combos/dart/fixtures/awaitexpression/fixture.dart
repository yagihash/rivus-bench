import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:13:14 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__call() async {
  p('fixture.dart:21:14 flow_await_future_value__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Future<void> flow_await_future_value__generic() async {
  p('fixture.dart:27:14 flow_await_future_value__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:33:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__file() async {
  p('fixture.dart:42:14 flow_await_future_value__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_await_future_value__pkg() async {
  p('fixture.dart:48:14 flow_await_future_value__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Future<void> flow_await_future_value__closure() async {
  p('fixture.dart:54:14 flow_await_future_value__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:57:17 func-lit');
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
    p('fixture.dart:72:16 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> flow_await_future_value__iface() async {
  p('fixture.dart:81:14 flow_await_future_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_await_future_value__field() async {
  p('fixture.dart:92:14 flow_await_future_value__field');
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
  p('fixture.dart:104:14 flow_await_future_value__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:123:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:129:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:135:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:144:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:150:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:156:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:159:17 func-lit');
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
    p('fixture.dart:174:16 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:183:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:194:14 ctrl_1__field');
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
  p('fixture.dart:206:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_future_value__call': flow_await_future_value__call, 'flow_await_future_value__generic': flow_await_future_value__generic, 'flow_await_future_value__file': flow_await_future_value__file, 'flow_await_future_value__pkg': flow_await_future_value__pkg, 'flow_await_future_value__closure': flow_await_future_value__closure, 'flow_await_future_value__iface': flow_await_future_value__iface, 'flow_await_future_value__field': flow_await_future_value__field, 'flow_await_future_value__elem': flow_await_future_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
