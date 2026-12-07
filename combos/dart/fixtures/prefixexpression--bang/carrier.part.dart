part of 'fixture.dart';

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}
