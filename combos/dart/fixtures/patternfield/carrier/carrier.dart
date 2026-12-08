import 'package:rivus_bench_rt/rt.dart';

class Pairflow_patfield_second__pkg {
  final int first;
  final int second;
  const Pairflow_patfield_second__pkg(this.first, this.second);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:9:6 ctxPkgI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__pkg(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__pkg(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__pkg {
  final int first;
  final int second;
  const Pairctrl_1__pkg(this.first, this.second);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:26:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__pkg(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__pkg(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second_string__pkg {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__pkg(this.first, this.second);
}

void ctxPkgSI(String ctxSrc) {
  p('carrier/carrier.dart:43:6 ctxPkgSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__pkg(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__pkg(second: var v)) {
    sinkString(v);
  }
}

class Pairctrl_2__pkg {
  final String first;
  final String second;
  const Pairctrl_2__pkg(this.first, this.second);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:60:6 ctxPkgSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__pkg(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__pkg(second: var v)) {
    sinkString(v);
  }
}
