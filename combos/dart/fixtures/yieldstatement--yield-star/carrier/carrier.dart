import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  Iterable<int> inner(int v) sync* {
    p('carrier/carrier.dart:5:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier/carrier.dart:9:17 outer');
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

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:6 ctxPkgC');
  Iterable<int> inner(int v) sync* {
    p('carrier/carrier.dart:24:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier/carrier.dart:28:17 outer');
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

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:41:6 ctxPkgSE');
  Iterable<String> inner(String v) sync* {
    p('carrier/carrier.dart:43:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('carrier/carrier.dart:47:20 outer');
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

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:60:6 ctxPkgSC');
  Iterable<String> inner(String v) sync* {
    p('carrier/carrier.dart:62:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('carrier/carrier.dart:66:20 outer');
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
