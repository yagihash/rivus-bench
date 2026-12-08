part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return l[0];
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  return l[0];
}
