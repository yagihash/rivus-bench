part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  int n;
  var x = 20;
  final c = 30;
  final u = 40;
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:5 ctxFileI');
  int n;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:5 ctxFileC');
  int n;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}
