part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__file.last = Dshflow_static_field__file(a);
  final Dshflow_static_field__file b = .last;
  sink(b.n);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__file.last = Dshctrl_1__file(a);
  final Dshctrl_1__file b = .last;
  sink(b.n);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__file.last = Dshflow_static_field_string__file(a);
  final Dshflow_static_field_string__file b = .last;
  sinkString(b.n);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__file.last = Dshctrl_2__file(a);
  final Dshctrl_2__file b = .last;
  sinkString(b.n);
}
