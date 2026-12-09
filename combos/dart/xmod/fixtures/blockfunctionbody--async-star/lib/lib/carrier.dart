import 'package:rivus_bench_rt/rt.dart';

Stream<int> giveflow_async_star_yield__xmod(int v) async* {
  p('lib/lib/carrier.dart:3:13 giveflow_async_star_yield__xmod');
  yield v;
}

Future<void> ctxXmodE(int ctxSrc) async {
  p('lib/lib/carrier.dart:8:14 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__xmod(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> givectrl_1__xmod(int v) async* {
  p('lib/lib/carrier.dart:19:13 givectrl_1__xmod');
  yield v;
}

Future<void> ctxXmodC(int ctxSrc) async {
  p('lib/lib/carrier.dart:24:14 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__xmod(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> giveflow_async_star_yield_string__xmod(String v) async* {
  p('lib/lib/carrier.dart:35:16 giveflow_async_star_yield_string__xmod');
  yield v;
}

Future<void> ctxXmodSE(String ctxSrc) async {
  p('lib/lib/carrier.dart:40:14 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__xmod(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> givectrl_2__xmod(String v) async* {
  p('lib/lib/carrier.dart:51:16 givectrl_2__xmod');
  yield v;
}

Future<void> ctxXmodSC(String ctxSrc) async {
  p('lib/lib/carrier.dart:56:14 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__xmod(a)) {
    r = x;
  }
  sinkString(r);
}
