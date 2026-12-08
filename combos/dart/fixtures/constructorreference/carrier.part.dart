part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__file.named;
  final r = f(a).n;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__file.named;
  final r = f(a).n;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__file.named;
  final r = f(a).n;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__file.named;
  final r = f(a).n;
  sinkString(r);
}
