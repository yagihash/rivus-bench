part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__file(a).y;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__file(a).y;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__file(a).y;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__file(a).y;
  sinkString(r);
}
