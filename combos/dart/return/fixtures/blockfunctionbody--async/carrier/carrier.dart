import 'package:rivus_bench_rt/rt.dart';

Future<int> giveflow_async_return__pkg(int v) async {
  p('carrier/carrier.dart:3:13 giveflow_async_return__pkg');
  return v;
}

Future<int> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:8:13 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__pkg(a);
  return r;
}

Future<int> givectrl_1__pkg(int v) async {
  p('carrier/carrier.dart:16:13 givectrl_1__pkg');
  return v;
}

Future<int> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:21:13 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__pkg(a);
  return r;
}
