part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}
