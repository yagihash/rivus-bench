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
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:22:6 ctxFileC');
  Iterable<int> inner(int v) sync* {
    p('carrier.part.dart:24:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier.part.dart:28:17 outer');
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

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:41:6 ctxFileSE');
  Iterable<String> inner(String v) sync* {
    p('carrier.part.dart:43:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('carrier.part.dart:47:20 outer');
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

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:60:6 ctxFileSC');
  Iterable<String> inner(String v) sync* {
    p('carrier.part.dart:62:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('carrier.part.dart:66:20 outer');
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
