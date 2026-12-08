part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_cascade_arg__file();
  o..put(a);
  sink(o.h);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__file();
  o..put(a);
  sink(o.h);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_cascade_arg_string__file();
  o..put(a);
  sinkString(o.h);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__file();
  o..put(a);
  sinkString(o.h);
}
