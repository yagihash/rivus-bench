part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__file();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__file();
  b[0] = a;
  final r = b[1];
  sink(r);
}
