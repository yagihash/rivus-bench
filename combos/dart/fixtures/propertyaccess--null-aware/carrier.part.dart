part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__file(a);
  final Gxflow_null_aware_field__file? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__file(a);
  final Gxflow_null_aware_cond__file? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__file(a);
  final Gxctrl_1__file? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__file(a);
  final Gxflow_null_aware_field_string__file? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:47:6 ctxFileSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__file(a);
  final Gxctrl_2__file? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}
