part of 'fixture.dart';

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__file.values[a & 1].index;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__file.values[a & 1].index;
  sink(r);
}
