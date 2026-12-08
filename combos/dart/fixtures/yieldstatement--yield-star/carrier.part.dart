part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  Iterable<int> inner(int v) sync* {
    p('carrier.part.dart:5:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier.part.dart:9:17 outer');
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

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileC');
  Iterable<int> inner(int v) sync* {
    p('carrier.part.dart:25:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier.part.dart:29:17 outer');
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

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:43:6 ctxFileSE');
  Iterable<String> inner(String v) sync* {
    p('carrier.part.dart:45:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('carrier.part.dart:49:20 outer');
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

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:63:6 ctxFileSC');
  Iterable<String> inner(String v) sync* {
    p('carrier.part.dart:65:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('carrier.part.dart:69:20 outer');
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
