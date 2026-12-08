part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:43:6 ctxFileSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}
