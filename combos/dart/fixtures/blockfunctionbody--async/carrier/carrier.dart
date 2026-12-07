import 'package:rivus_bench_rt/rt.dart';

Future<int> giveflow_async_return__pkg(int v) async {
  p('carrier/carrier.dart:3:13 giveflow_async_return__pkg');
  return v;
}

Future<void> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:8:14 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__pkg(a);
  sink(r);
}

Future<int> givectrl_1__pkg(int v) async {
  p('carrier/carrier.dart:16:13 givectrl_1__pkg');
  return v;
}

Future<void> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:21:14 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__pkg(a);
  sink(r);
}
