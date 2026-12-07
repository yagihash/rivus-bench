part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__file();
  b.v = a;
  final r = b.v;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__file();
  b.v = a;
  final r = b.v;
  sink(r);
}
