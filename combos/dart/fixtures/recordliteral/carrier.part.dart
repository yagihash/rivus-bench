part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = (a, b);
  sinkString(r.$1 * 2 + r.$2);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = (a, b);
  sinkString(r.$1 * 2 + r.$2);
}
