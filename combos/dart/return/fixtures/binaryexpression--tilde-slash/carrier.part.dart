part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 30;
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  return y;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  return y;
}
