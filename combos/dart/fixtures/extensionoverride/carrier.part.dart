part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__file();
  b.v = a;
  final r = EoExtflow_extension_override_getter__file(b).peek;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__file();
  b.v = a;
  final r = EoExtctrl_1__file(b).peek;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__file();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__file(b).peek;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__file();
  b.v = a;
  final r = EoExtctrl_2__file(b).peek;
  sinkString(r);
}
