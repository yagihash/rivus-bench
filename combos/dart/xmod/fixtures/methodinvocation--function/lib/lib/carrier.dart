import 'package:rivus_bench_rt/rt.dart';

int idfnflow_fn_arg_result__xmod(int a) {
  p('lib/lib/carrier.dart:3:5 idfnflow_fn_arg_result__xmod');
  return a;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__xmod(a);
  sink(r);
}

int idfnctrl_1__xmod(int a) {
  p('lib/lib/carrier.dart:16:5 idfnctrl_1__xmod');
  return a;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__xmod(a);
  sink(r);
}

String idfnflow_fn_arg_result_string__xmod(String a) {
  p('lib/lib/carrier.dart:29:8 idfnflow_fn_arg_result_string__xmod');
  return a;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__xmod(a);
  sinkString(r);
}

String idfnctrl_2__xmod(String a) {
  p('lib/lib/carrier.dart:42:8 idfnctrl_2__xmod');
  return a;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__xmod(a);
  sinkString(r);
}

int idfnflow_fn_arg_result__xmod_deep(int a) {
  p('lib/lib/carrier.dart:55:5 idfnflow_fn_arg_result__xmod_deep');
  return a;
}

void ctxXmodDeepE(int ctxSrc) {
  p('lib/lib/carrier.dart:60:6 ctxXmodDeepE');
  ctxXmodInnerE(ctxSrc);
}

void ctxXmodInnerE(int ctxSrc) {
  p('lib/lib/carrier.dart:65:6 ctxXmodInnerE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__xmod_deep(a);
  sink(r);
}

int idfnflow_fn_arg_result__xmod_method(int a) {
  p('lib/lib/carrier.dart:73:5 idfnflow_fn_arg_result__xmod_method');
  return a;
}

class ClientE {
  void open(int ctxSrc) {
    p('lib/lib/carrier.dart:79:8 ClientE.open');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__xmod_method(a);
    sink(r);
  }
}

int idfnctrl_1__xmod_deep(int a) {
  p('lib/lib/carrier.dart:88:5 idfnctrl_1__xmod_deep');
  return a;
}

void ctxXmodDeepC(int ctxSrc) {
  p('lib/lib/carrier.dart:93:6 ctxXmodDeepC');
  ctxXmodInnerC(ctxSrc);
}

void ctxXmodInnerC(int ctxSrc) {
  p('lib/lib/carrier.dart:98:6 ctxXmodInnerC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__xmod_deep(a);
  sink(r);
}

int idfnctrl_1__xmod_method(int a) {
  p('lib/lib/carrier.dart:106:5 idfnctrl_1__xmod_method');
  return a;
}

class ClientC {
  void open(int ctxSrc) {
    p('lib/lib/carrier.dart:112:8 ClientC.open');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__xmod_method(a);
    sink(r);
  }
}

String idfnflow_fn_arg_result_string__xmod_deep(String a) {
  p('lib/lib/carrier.dart:121:8 idfnflow_fn_arg_result_string__xmod_deep');
  return a;
}

void ctxXmodDeepSE(String ctxSrc) {
  p('lib/lib/carrier.dart:126:6 ctxXmodDeepSE');
  ctxXmodInnerSE(ctxSrc);
}

void ctxXmodInnerSE(String ctxSrc) {
  p('lib/lib/carrier.dart:131:6 ctxXmodInnerSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__xmod_deep(a);
  sinkString(r);
}

String idfnflow_fn_arg_result_string__xmod_method(String a) {
  p('lib/lib/carrier.dart:139:8 idfnflow_fn_arg_result_string__xmod_method');
  return a;
}

class ClientSE {
  void open(String ctxSrc) {
    p('lib/lib/carrier.dart:145:8 ClientSE.open');
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__xmod_method(a);
    sinkString(r);
  }
}

String idfnctrl_2__xmod_deep(String a) {
  p('lib/lib/carrier.dart:154:8 idfnctrl_2__xmod_deep');
  return a;
}

void ctxXmodDeepSC(String ctxSrc) {
  p('lib/lib/carrier.dart:159:6 ctxXmodDeepSC');
  ctxXmodInnerSC(ctxSrc);
}

void ctxXmodInnerSC(String ctxSrc) {
  p('lib/lib/carrier.dart:164:6 ctxXmodInnerSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__xmod_deep(a);
  sinkString(r);
}

String idfnctrl_2__xmod_method(String a) {
  p('lib/lib/carrier.dart:172:8 idfnctrl_2__xmod_method');
  return a;
}

class ClientSC {
  void open(String ctxSrc) {
    p('lib/lib/carrier.dart:178:8 ClientSC.open');
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__xmod_method(a);
    sinkString(r);
  }
}
