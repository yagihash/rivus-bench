part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:5 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}
