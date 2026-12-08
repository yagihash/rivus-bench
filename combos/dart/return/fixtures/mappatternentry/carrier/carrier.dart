import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:14:5 ctxPkgC');
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}
