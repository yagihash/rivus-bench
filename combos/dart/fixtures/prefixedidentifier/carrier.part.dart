part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__file();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__file.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__file.s;
  sink(x + y + z);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__file();
  o.f = a;
  o.v = b;
  Fxctrl_1__file.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__file.s;
  sink(x + y + z);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__file();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__file.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__file.s;
  sinkString(x + y + z);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:51:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__file();
  o.f = a;
  o.v = b;
  Fxctrl_2__file.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__file.s;
  sinkString(x + y + z);
}
