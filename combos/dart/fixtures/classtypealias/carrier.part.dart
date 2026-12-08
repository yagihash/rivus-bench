part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__file();
  final r = h.pass(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__file();
  final r = h.pass(a);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__file();
  final r = h.pass(a);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__file();
  final r = h.pass(a);
  sinkString(r);
}
