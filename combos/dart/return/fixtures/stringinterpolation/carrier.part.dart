part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__file(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:5 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__file(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}
