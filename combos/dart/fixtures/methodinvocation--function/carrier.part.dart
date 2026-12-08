part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__file(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__file(a);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__file(a);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__file(a);
  sinkString(r);
}
