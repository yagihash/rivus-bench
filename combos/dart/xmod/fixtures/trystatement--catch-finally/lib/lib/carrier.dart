import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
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

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodI');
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

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodC');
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

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSE');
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

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:83:6 ctxXmodSC');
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
