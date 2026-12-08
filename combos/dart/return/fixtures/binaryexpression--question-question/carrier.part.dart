part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:12:5 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:21:5 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return x;
}
