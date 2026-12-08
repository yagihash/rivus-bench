part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 20;
  final x = (ctxSrc);
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:5 ctxFileC');
  final u = ctxSrc;
  final x = (10);
  return x;
}
