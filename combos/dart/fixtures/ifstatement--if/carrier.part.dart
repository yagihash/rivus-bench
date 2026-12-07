part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}
