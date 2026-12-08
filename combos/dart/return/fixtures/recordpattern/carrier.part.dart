part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  return b;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  return b;
}
