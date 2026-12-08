import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  Iterable<int> gen(int v) sync* {
    p('carrier/carrier.dart:5:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgC');
  Iterable<int> gen(int v) sync* {
    p('carrier/carrier.dart:21:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgSE');
  Iterable<String> gen(String v) sync* {
    p('carrier/carrier.dart:37:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:51:6 ctxPkgSC');
  Iterable<String> gen(String v) sync* {
    p('carrier/carrier.dart:53:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}
