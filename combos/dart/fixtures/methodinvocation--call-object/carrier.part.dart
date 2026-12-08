part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_arg_result__file();
  final r = o.call(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__file();
  final r = o.call(a);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_arg_result_string__file();
  final r = o.call(a);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__file();
  final r = o.call(a);
  sinkString(r);
}
