part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__file();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:15:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__file();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__file();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:39:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__file();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}
