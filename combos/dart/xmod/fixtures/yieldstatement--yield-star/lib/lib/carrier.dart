import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  Iterable<int> inner(int v) sync* {
    p('lib/lib/carrier.dart:5:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('lib/lib/carrier.dart:9:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodC');
  Iterable<int> inner(int v) sync* {
    p('lib/lib/carrier.dart:25:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('lib/lib/carrier.dart:29:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSE');
  Iterable<String> inner(String v) sync* {
    p('lib/lib/carrier.dart:45:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('lib/lib/carrier.dart:49:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSC');
  Iterable<String> inner(String v) sync* {
    p('lib/lib/carrier.dart:65:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('lib/lib/carrier.dart:69:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}
