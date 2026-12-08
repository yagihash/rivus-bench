part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:5 ctxFileC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}
