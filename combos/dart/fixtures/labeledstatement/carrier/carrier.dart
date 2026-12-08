import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 10;
  final c = 30;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = ctxSrc;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:18:6 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:48:6 ctxPkgSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:63:6 ctxPkgSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = "c20";
  }
  sinkString(x);
}
