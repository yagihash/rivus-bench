part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__file(l0);
  final rr = kflow_left__file(r0);
  final r = l != rr;
  return r ? 1 : 0;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:5 ctxFileC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__file(l0);
  final rr = kctrl_1__file(r0);
  final r = l != rr;
  return r ? 1 : 0;
}
