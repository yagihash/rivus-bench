part of 'fixture.dart';

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileI');
  final u = 30;
  final r = ctxSrc <= 20;
  sink(r ? 1 : 0);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:6 ctxFileC');
  final u = ctxSrc;
  final r = 10 <= 20;
  sink(r ? 1 : 0);
}
