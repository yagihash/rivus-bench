import 'package:rivus_bench_rt/rt.dart';
import 'package:xmod_lib/carrier.dart' as carrier;

void fixture() {
  p('app/fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> flow_awaitfor_first__xmod() async {
  p('app/fixture.dart:11:14 flow_awaitfor_first__xmod');
  final ctxS = source();
  await carrier.ctxXmodE(ctxS);
}

Future<void> flow_awaitfor_cond__xmod() async {
  p('app/fixture.dart:17:14 flow_awaitfor_cond__xmod');
  final ctxS = source();
  await carrier.ctxXmodI(ctxS);
}

Future<void> ctrl_1__xmod() async {
  p('app/fixture.dart:23:14 ctrl_1__xmod');
  final ctxS = source();
  await carrier.ctxXmodC(ctxS);
}

Future<void> flow_awaitfor_first_string__xmod() async {
  p('app/fixture.dart:29:14 flow_awaitfor_first_string__xmod');
  final ctxS = sourceString();
  await carrier.ctxXmodSE(ctxS);
}

Future<void> ctrl_2__xmod() async {
  p('app/fixture.dart:35:14 ctrl_2__xmod');
  final ctxS = sourceString();
  await carrier.ctxXmodSC(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__xmod': flow_awaitfor_first__xmod, 'flow_awaitfor_cond__xmod': flow_awaitfor_cond__xmod, 'ctrl_1__xmod': ctrl_1__xmod, 'flow_awaitfor_first_string__xmod': flow_awaitfor_first_string__xmod, 'ctrl_2__xmod': ctrl_2__xmod};
