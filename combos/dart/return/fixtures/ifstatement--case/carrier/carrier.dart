import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return x;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:15:5 ctxPkgI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:27:5 ctxPkgC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return x;
}
