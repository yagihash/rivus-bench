part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__file.values[a & 1].index;
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__file.values[a & 1].index;
  return r;
}
