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

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__file();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__file();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}
