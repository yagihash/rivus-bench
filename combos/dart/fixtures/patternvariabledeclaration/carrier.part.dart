part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = 10;
  final b = ctxSrc;
  var (c, e) = (a, b);
  final u = 30;
  sink(e);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = ctxSrc;
  sink(e);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final a = "c10";
  final b = ctxSrc;
  var (c, e) = (a, b);
  final u = "c30";
  sinkString(e);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final a = "c10";
  final b = "c20";
  var (c, e) = (a, b);
  final u = ctxSrc;
  sinkString(e);
}
