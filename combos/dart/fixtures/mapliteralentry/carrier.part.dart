part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:39:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}
