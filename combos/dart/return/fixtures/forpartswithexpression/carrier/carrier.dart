import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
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

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:5 ctxPkgI');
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

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:5 ctxPkgC');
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
