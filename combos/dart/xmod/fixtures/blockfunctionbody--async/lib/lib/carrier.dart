import 'package:rivus_bench_rt/rt.dart';

Future<int> giveflow_async_return__xmod(int v) async {
  p('lib/lib/carrier.dart:3:13 giveflow_async_return__xmod');
  return v;
}

Future<void> ctxXmodE(int ctxSrc) async {
  p('lib/lib/carrier.dart:8:14 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__xmod(a);
  sink(r);
}

Future<int> givectrl_1__xmod(int v) async {
  p('lib/lib/carrier.dart:16:13 givectrl_1__xmod');
  return v;
}

Future<void> ctxXmodC(int ctxSrc) async {
  p('lib/lib/carrier.dart:21:14 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__xmod(a);
  sink(r);
}

Future<String> giveflow_async_return_string__xmod(String v) async {
  p('lib/lib/carrier.dart:29:16 giveflow_async_return_string__xmod');
  return v;
}

Future<void> ctxXmodSE(String ctxSrc) async {
  p('lib/lib/carrier.dart:34:14 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__xmod(a);
  sinkString(r);
}

Future<String> givectrl_2__xmod(String v) async {
  p('lib/lib/carrier.dart:42:16 givectrl_2__xmod');
  return v;
}

Future<void> ctxXmodSC(String ctxSrc) async {
  p('lib/lib/carrier.dart:47:14 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__xmod(a);
  sinkString(r);
}
