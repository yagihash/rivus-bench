part of 'fixture.dart';

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__file(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__file(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}
