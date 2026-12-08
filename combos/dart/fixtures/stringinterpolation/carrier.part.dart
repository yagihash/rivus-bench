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

void ctxFileSI(String ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__file(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__file(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}
