part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__file(a);
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__file(a);
  return r;
}
