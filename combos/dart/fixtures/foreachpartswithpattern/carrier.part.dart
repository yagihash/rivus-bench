part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final l = [(10, ctxSrc)];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final l = [(10, 20)];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sink(b);
  }
}
