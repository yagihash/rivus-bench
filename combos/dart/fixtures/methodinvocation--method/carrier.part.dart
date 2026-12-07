part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__file();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__file();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}
