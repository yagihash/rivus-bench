part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final l = ["", "mark"];
  l[k & 1] = a;
  final r = l[0];
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:47:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final l = ["", "mark"];
  l[k & 1] = a;
  final r = l[0];
  sinkString(r);
}
