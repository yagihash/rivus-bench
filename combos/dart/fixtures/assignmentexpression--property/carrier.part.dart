part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__file();
  o.f = a;
  final r = o.f;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__file();
  o.f = a;
  final r = o.f;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_field_store_string__file();
  o.f = a;
  final r = o.f;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__file();
  o.f = a;
  final r = o.f;
  sinkString(r);
}
