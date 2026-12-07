part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}
