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

Future<String> giveflow_async_return_string__pkg(String v) async {
  p('carrier/carrier.dart:29:16 giveflow_async_return_string__pkg');
  return v;
}

Future<void> ctxPkgSE(String ctxSrc) async {
  p('carrier/carrier.dart:34:14 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__pkg(a);
  sinkString(r);
}

Future<String> givectrl_2__pkg(String v) async {
  p('carrier/carrier.dart:42:16 givectrl_2__pkg');
  return v;
}

Future<void> ctxPkgSC(String ctxSrc) async {
  p('carrier/carrier.dart:47:14 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__pkg(a);
  sinkString(r);
}
