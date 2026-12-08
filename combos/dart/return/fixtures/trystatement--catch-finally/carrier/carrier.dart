import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var x = 0;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = ctxSrc;
  } catch (e) {
    x = 20;
  } finally {
    if (d()) {
      x = 30;
    }
  }
  return x;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:23:5 ctxPkgI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = 10;
  } catch (e) {
    x = 20;
  } finally {
    if (d()) {
      x = 30;
    }
  }
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:43:5 ctxPkgC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = 10;
  } catch (e) {
    x = 20;
  } finally {
    if (d()) {
      x = 30;
    }
  }
  return x;
}
