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

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:63:6 ctxPkgSE');
  var x = "";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = ctxSrc;
  } catch (e) {
    x = "c20";
  } finally {
    if (d()) {
      x = "c30";
    }
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:83:6 ctxPkgSC');
  var x = "";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = "c10";
  } catch (e) {
    x = "c20";
  } finally {
    if (d()) {
      x = "c30";
    }
  }
  sinkString(x);
}
