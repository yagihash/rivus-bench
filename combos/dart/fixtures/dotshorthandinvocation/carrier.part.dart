part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__file b = .make(a);
  sink(b.n);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__file b = .make(a);
  sink(b.n);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__file b = .make(a);
  sinkString(b.n);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__file b = .make(a);
  sinkString(b.n);
}
