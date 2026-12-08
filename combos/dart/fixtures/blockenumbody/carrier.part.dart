part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__file.low;
  final r = l.bump(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__file.low;
  final r = l.bump(a);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__file.low;
  final r = l.bump(a);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__file.low;
  final r = l.bump(a);
  sinkString(r);
}
