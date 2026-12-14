import 'package:rivus_bench_rt/rt.dart';

Iterable<int> giveflow_sync_star_yield__xmod(int v) sync* {
  p('lib/lib/carrier.dart:3:15 giveflow_sync_star_yield__xmod');
  yield v;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield__xmod(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__xmod(int v) sync* {
  p('lib/lib/carrier.dart:19:15 givectrl_1__xmod');
  yield v;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:24:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__xmod(a)) {
    r = x;
  }
  sink(r);
}

Iterable<String> giveflow_sync_star_yield_string__xmod(String v) sync* {
  p('lib/lib/carrier.dart:35:18 giveflow_sync_star_yield_string__xmod');
  yield v;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:40:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string__xmod(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__xmod(String v) sync* {
  p('lib/lib/carrier.dart:51:18 givectrl_2__xmod');
  yield v;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:56:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in givectrl_2__xmod(a)) {
    r = x;
  }
  sinkString(r);
}
