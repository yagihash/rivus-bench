part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final c = 30;
  final u = 40;
  final x = (c >= 0 && d()) ? ctxSrc : 20;
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  final x = (c >= 0 && d()) ? 10 : 20;
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:5 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  final x = (c >= 0 && d()) ? 10 : 20;
  return x;
}
