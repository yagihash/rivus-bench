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
  final Iterable<int> ctxIt = giveflow_sync_star_yield__xmod(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__xmod(int v) sync* {
  p('lib/lib/carrier.dart:20:15 givectrl_1__xmod');
  yield v;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:25:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__xmod(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<String> giveflow_sync_star_yield_string__xmod(String v) sync* {
  p('lib/lib/carrier.dart:37:18 giveflow_sync_star_yield_string__xmod');
  yield v;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__xmod(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__xmod(String v) sync* {
  p('lib/lib/carrier.dart:54:18 givectrl_2__xmod');
  yield v;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__xmod(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}
