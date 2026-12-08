part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final s = <String>{a, b};
  sinkString(s.first * 2 + s.last);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final s = <String>{a, b};
  sinkString(s.first * 2 + s.last);
}
