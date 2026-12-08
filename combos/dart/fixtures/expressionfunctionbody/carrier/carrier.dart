import 'package:rivus_bench_rt/rt.dart';

int giveflow_arrow_body_result__pkg(int v) => v; // @p 46-47 carrier/carrier.dart:3:5 giveflow_arrow_body_result__pkg

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:5:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__pkg(a);
  sink(r);
}

int givectrl_1__pkg(int v) => v; // @p 30-31 carrier/carrier.dart:13:5 givectrl_1__pkg

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__pkg(a);
  sink(r);
}

String giveflow_arrow_body_result_string__pkg(String v) => v; // @p 59-60 carrier/carrier.dart:23:8 giveflow_arrow_body_result_string__pkg

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:25:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__pkg(a);
  sinkString(r);
}

String givectrl_2__pkg(String v) => v; // @p 36-37 carrier/carrier.dart:33:8 givectrl_2__pkg

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__pkg(a);
  sinkString(r);
}
