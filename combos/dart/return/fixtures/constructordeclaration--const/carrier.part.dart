part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__file(a).sum;
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__file(a).sum;
  return r;
}
