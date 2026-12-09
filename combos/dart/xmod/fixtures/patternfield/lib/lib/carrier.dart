import 'package:rivus_bench_rt/rt.dart';

class Pairflow_patfield_second__xmod {
  final int first;
  final int second;
  const Pairflow_patfield_second__xmod(this.first, this.second);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:9:6 ctxXmodI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__xmod(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__xmod(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__xmod {
  final int first;
  final int second;
  const Pairctrl_1__xmod(this.first, this.second);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:26:6 ctxXmodC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__xmod(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__xmod(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second_string__xmod {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__xmod(this.first, this.second);
}

void ctxXmodSI(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__xmod(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__xmod(second: var v)) {
    sinkString(v);
  }
}

class Pairctrl_2__xmod {
  final String first;
  final String second;
  const Pairctrl_2__xmod(this.first, this.second);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:60:6 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__xmod(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__xmod(second: var v)) {
    sinkString(v);
  }
}
