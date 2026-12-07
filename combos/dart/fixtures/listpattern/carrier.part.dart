part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, var x]) {
    sink(x);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, var x]) {
    sink(x);
  }
}
