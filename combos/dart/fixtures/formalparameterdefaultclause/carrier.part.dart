part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__file(a);
  final r2 = growflow_default_kept_arg__file(-5, b);
  final r = r1 + r2;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__file(a);
  final r2 = growctrl_1__file(-5, b);
  final r = r1 + r2;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__file(a);
  final r2 = growflow_default_kept_arg_string__file("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__file(a);
  final r2 = growctrl_2__file("mark", b);
  final r = r1 + r2;
  sinkString(r);
}
