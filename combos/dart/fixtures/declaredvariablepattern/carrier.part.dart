part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final Object o = ctxSrc;
  final u = 20;
  if (o case int n) {
    sink(n);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final Object o = 10;
  final u = ctxSrc;
  if (o case int n) {
    sink(n);
  }
}
