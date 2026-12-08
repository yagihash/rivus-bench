part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}
