part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__file();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__file();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__file();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__file();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}
