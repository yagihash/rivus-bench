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
