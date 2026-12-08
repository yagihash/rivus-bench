part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  final u = 30;
  final r = ctxSrc <= 20;
  return r ? 1 : 0;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:5 ctxFileC');
  final u = ctxSrc;
  final r = 10 <= 20;
  return r ? 1 : 0;
}
