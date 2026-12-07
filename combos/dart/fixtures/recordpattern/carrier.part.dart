part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}
