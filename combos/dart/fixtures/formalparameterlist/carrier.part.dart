part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__file(a, q: b);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__file(a, q: b);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__file(a, q: b);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__file(a, q: b);
  sinkString(r);
}
