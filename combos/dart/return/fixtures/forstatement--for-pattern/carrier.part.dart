part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:5 ctxFileI');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:5 ctxFileC');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}
