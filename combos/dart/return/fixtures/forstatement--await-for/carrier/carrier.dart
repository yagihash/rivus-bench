import 'package:rivus_bench_rt/rt.dart';

Stream<int> genflow_awaitfor_first__pkg(int a, int b) async* {
  p('carrier/carrier.dart:3:13 genflow_awaitfor_first__pkg');
  yield a;
  yield b;
}

Future<int> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:9:13 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__pkg(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Stream<int> genflow_awaitfor_cond__pkg(int a, int b) async* {
  p('carrier/carrier.dart:25:13 genflow_awaitfor_cond__pkg');
  yield a;
  yield b;
}

Future<int> ctxPkgI(int ctxSrc) async {
  p('carrier/carrier.dart:31:13 ctxPkgI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__pkg(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Stream<int> genctrl_1__pkg(int a, int b) async* {
  p('carrier/carrier.dart:47:13 genctrl_1__pkg');
  yield a;
  yield b;
}

Future<int> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:53:13 ctxPkgC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__pkg(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}
