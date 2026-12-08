part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => ctxSrc,
    >= 5 => 20,
    _ => 30,
  };
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:5 ctxFileI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:5 ctxFileC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  return x;
}
