part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 20;
  final int? n = ctxSrc;
  final x = n!;
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final u = ctxSrc;
  final int? n = 10;
  final x = n!;
  return x;
}
