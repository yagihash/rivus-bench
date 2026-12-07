part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__file();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:15:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__file();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}
