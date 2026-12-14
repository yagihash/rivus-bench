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
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:22:6 ctxXmodC');
  Iterable<int> inner(int v) sync* {
    p('lib/lib/carrier.dart:24:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('lib/lib/carrier.dart:28:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:41:6 ctxXmodSE');
  Iterable<String> inner(String v) sync* {
    p('lib/lib/carrier.dart:43:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('lib/lib/carrier.dart:47:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:60:6 ctxXmodSC');
  Iterable<String> inner(String v) sync* {
    p('lib/lib/carrier.dart:62:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('lib/lib/carrier.dart:66:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}
