part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__file(a).sum;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__file(a).sum;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__file(a).sum;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__file(a).sum;
  sinkString(r);
}
