part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}
