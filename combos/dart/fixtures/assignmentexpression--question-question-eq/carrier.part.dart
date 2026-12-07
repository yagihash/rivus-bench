part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 30;
  final u = 40;
  int? x = c >= 0 && d() ? ctxSrc : null;
  x ??= 20;
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}
