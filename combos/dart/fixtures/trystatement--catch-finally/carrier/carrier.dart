import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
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
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgI');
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
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:43:6 ctxPkgC');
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
  sink(x);
}
