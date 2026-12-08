part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  return m[0] ?? -5;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:12:5 ctxFileI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {k & 1: a, 2: 0};
  return m[0] ?? -5;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:21:5 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  return m[0] ?? -5;
}
