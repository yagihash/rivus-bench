import 'package:rivus_bench_rt/rt.dart';

class Pairflow_patfield_second__pkg {
  final int first;
  final int second;
  const Pairflow_patfield_second__pkg(this.first, this.second);
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:9:5 ctxPkgI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__pkg(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__pkg(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

class Pairctrl_1__pkg {
  final int first;
  final int second;
  const Pairctrl_1__pkg(this.first, this.second);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:28:5 ctxPkgC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__pkg(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__pkg(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}
