part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}
