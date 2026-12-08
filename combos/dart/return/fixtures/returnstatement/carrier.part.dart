part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__file(a, b, c);
  return r;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:13:5 ctxFileI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__file(a, b, c);
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:23:5 ctxFileC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__file(a, b, c);
  return r;
}
