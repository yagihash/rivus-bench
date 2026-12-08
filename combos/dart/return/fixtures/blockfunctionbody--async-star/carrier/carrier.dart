import 'package:rivus_bench_rt/rt.dart';

Stream<int> giveflow_async_star_yield__pkg(int v) async* {
  p('carrier/carrier.dart:3:13 giveflow_async_star_yield__pkg');
  yield v;
}

Future<int> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:8:13 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__pkg(a)) {
    r = x;
  }
  return r;
}

Stream<int> givectrl_1__pkg(int v) async* {
  p('carrier/carrier.dart:19:13 givectrl_1__pkg');
  yield v;
}

Future<int> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:24:13 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__pkg(a)) {
    r = x;
  }
  return r;
}
