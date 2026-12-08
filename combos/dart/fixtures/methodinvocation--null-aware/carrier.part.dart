part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__file();
  final Fxflow_null_aware_arg__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__file();
  final Fxflow_null_aware_cond__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__file();
  final Fxctrl_1__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__file();
  final Fxflow_null_aware_arg_string__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:47:6 ctxFileSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__file();
  final Fxctrl_2__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}
