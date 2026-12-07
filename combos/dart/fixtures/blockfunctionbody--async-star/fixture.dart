import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield__call(int v) async* {
  p('fixture.dart:13:13 giveflow_async_star_yield__call');
  yield v;
}

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__call(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__call() async {
  p('fixture.dart:29:14 flow_async_star_yield__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Stream<int> giveflow_async_star_yield__generic(int v) async* {
  p('fixture.dart:35:13 giveflow_async_star_yield__generic');
  yield v;
}

Future<void> flow_async_star_yield__generic() async {
  p('fixture.dart:40:14 flow_async_star_yield__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:46:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__generic(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> giveflow_async_star_yield__file(int v) async* {
  p('fixture.dart:58:13 giveflow_async_star_yield__file');
  yield v;
}

Future<void> flow_async_star_yield__file() async {
  p('fixture.dart:63:14 flow_async_star_yield__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_async_star_yield__pkg() async {
  p('fixture.dart:69:14 flow_async_star_yield__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Stream<int> giveflow_async_star_yield__closure(int v) async* {
  p('fixture.dart:75:13 giveflow_async_star_yield__closure');
  yield v;
}

Future<void> flow_async_star_yield__closure() async {
  p('fixture.dart:80:14 flow_async_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:83:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__closure(a)) {
      r = x;
    }
    sink(r);
  };
  await ctxCl();
}

Stream<int> giveflow_async_star_yield__iface(int v) async* {
  p('fixture.dart:96:13 giveflow_async_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:106:16 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__iface(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_async_star_yield__iface() async {
  p('fixture.dart:118:14 flow_async_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

Stream<int> giveflow_async_star_yield__field(int v) async* {
  p('fixture.dart:125:13 giveflow_async_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_async_star_yield__field() async {
  p('fixture.dart:134:14 flow_async_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__field(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> giveflow_async_star_yield__elem(int v) async* {
  p('fixture.dart:149:13 giveflow_async_star_yield__elem');
  yield v;
}

Future<void> flow_async_star_yield__elem() async {
  p('fixture.dart:154:14 flow_async_star_yield__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__elem(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> givectrl_1__call(int v) async* {
  p('fixture.dart:168:13 givectrl_1__call');
  yield v;
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:173:14 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__call(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:184:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Stream<int> givectrl_1__generic(int v) async* {
  p('fixture.dart:190:13 givectrl_1__generic');
  yield v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:195:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:201:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__generic(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> givectrl_1__file(int v) async* {
  p('fixture.dart:213:13 givectrl_1__file');
  yield v;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:218:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:224:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Stream<int> givectrl_1__closure(int v) async* {
  p('fixture.dart:230:13 givectrl_1__closure');
  yield v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:235:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:238:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__closure(a)) {
      r = x;
    }
    sink(r);
  };
  await ctxCl();
}

Stream<int> givectrl_1__iface(int v) async* {
  p('fixture.dart:251:13 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:261:16 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__iface(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:273:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

Stream<int> givectrl_1__field(int v) async* {
  p('fixture.dart:280:13 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:289:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__field(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> givectrl_1__elem(int v) async* {
  p('fixture.dart:304:13 givectrl_1__elem');
  yield v;
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:309:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__elem(a)) {
    r = x;
  }
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield__call': flow_async_star_yield__call, 'flow_async_star_yield__generic': flow_async_star_yield__generic, 'flow_async_star_yield__file': flow_async_star_yield__file, 'flow_async_star_yield__pkg': flow_async_star_yield__pkg, 'flow_async_star_yield__closure': flow_async_star_yield__closure, 'flow_async_star_yield__iface': flow_async_star_yield__iface, 'flow_async_star_yield__field': flow_async_star_yield__field, 'flow_async_star_yield__elem': flow_async_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
