part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__file();
  o.s = a;
  final r = o.s;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__file();
  o.s = a;
  final r = o.s;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__file();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__file();
  o.s = a;
  final r = o.s;
  sinkString(r);
}
