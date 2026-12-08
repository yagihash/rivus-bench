import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = ctxSrc;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  return x;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:25:5 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:47:5 ctxPkgC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  return x;
}
