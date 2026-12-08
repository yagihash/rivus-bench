part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__file<int>.of(a).a;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__file<int>.of(a).a;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__file<String>.of(a).a;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__file<String>.of(a).a;
  sinkString(r);
}
