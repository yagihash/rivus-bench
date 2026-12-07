part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  sink(y);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  sink(y);
}
