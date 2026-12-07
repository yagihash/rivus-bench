part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}
