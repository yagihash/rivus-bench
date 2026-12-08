part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:5 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}
