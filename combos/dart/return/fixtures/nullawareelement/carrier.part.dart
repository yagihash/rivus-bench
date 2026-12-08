part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  return l.last;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:13:5 ctxFileI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  return l.last;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:23:5 ctxFileC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  return l.last;
}
