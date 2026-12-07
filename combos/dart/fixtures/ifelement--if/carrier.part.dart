part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}
