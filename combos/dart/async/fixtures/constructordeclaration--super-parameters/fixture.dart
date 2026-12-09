import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Baseflow_super_arg_field__await {
  final int a;
  final int b;
  Baseflow_super_arg_field__await(this.a, this.b);
}

class Derivedflow_super_arg_field__await extends Baseflow_super_arg_field__await {
  Derivedflow_super_arg_field__await(super.a, super.b);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__await(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__await() async {
  p('fixture.dart:29:14 flow_super_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Baseflow_super_arg_field__then {
  final int a;
  final int b;
  Baseflow_super_arg_field__then(this.a, this.b);
}

class Derivedflow_super_arg_field__then extends Baseflow_super_arg_field__then {
  Derivedflow_super_arg_field__then(super.a, super.b);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__then(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__then() async {
  p('fixture.dart:53:14 flow_super_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Baseflow_super_arg_field__listen {
  final int a;
  final int b;
  Baseflow_super_arg_field__listen(this.a, this.b);
}

class Derivedflow_super_arg_field__listen extends Baseflow_super_arg_field__listen {
  Derivedflow_super_arg_field__listen(super.a, super.b);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__listen(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__listen() async {
  p('fixture.dart:78:14 flow_super_arg_field__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Baseflow_super_arg_field__awaitfor {
  final int a;
  final int b;
  Baseflow_super_arg_field__awaitfor(this.a, this.b);
}

class Derivedflow_super_arg_field__awaitfor extends Baseflow_super_arg_field__awaitfor {
  Derivedflow_super_arg_field__awaitfor(super.a, super.b);
}

Future<void> flow_super_arg_field__awaitfor() async {
  p('fixture.dart:99:14 flow_super_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__awaitfor(a, 0).a;
    sink(r);
  }
}

class Basectrl_1__await {
  final int a;
  final int b;
  Basectrl_1__await(this.a, this.b);
}

class Derivedctrl_1__await extends Basectrl_1__await {
  Derivedctrl_1__await(super.a, super.b);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:121:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__await(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:129:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Basectrl_1__then {
  final int a;
  final int b;
  Basectrl_1__then(this.a, this.b);
}

class Derivedctrl_1__then extends Basectrl_1__then {
  Derivedctrl_1__then(super.a, super.b);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:145:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__then(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:153:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Basectrl_1__listen {
  final int a;
  final int b;
  Basectrl_1__listen(this.a, this.b);
}

class Derivedctrl_1__listen extends Basectrl_1__listen {
  Derivedctrl_1__listen(super.a, super.b);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:170:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__listen(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:178:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Basectrl_1__awaitfor {
  final int a;
  final int b;
  Basectrl_1__awaitfor(this.a, this.b);
}

class Derivedctrl_1__awaitfor extends Basectrl_1__awaitfor {
  Derivedctrl_1__awaitfor(super.a, super.b);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:199:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__awaitfor(a, 0).a;
    sink(r);
  }
}

class Baseflow_super_arg_field_string__await {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__await(this.a, this.b);
}

class Derivedflow_super_arg_field_string__await extends Baseflow_super_arg_field_string__await {
  Derivedflow_super_arg_field_string__await(super.a, super.b);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:221:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__await(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__await() async {
  p('fixture.dart:229:14 flow_super_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Baseflow_super_arg_field_string__then {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__then(this.a, this.b);
}

class Derivedflow_super_arg_field_string__then extends Baseflow_super_arg_field_string__then {
  Derivedflow_super_arg_field_string__then(super.a, super.b);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:245:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__then(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__then() async {
  p('fixture.dart:253:14 flow_super_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Baseflow_super_arg_field_string__listen {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__listen(this.a, this.b);
}

class Derivedflow_super_arg_field_string__listen extends Baseflow_super_arg_field_string__listen {
  Derivedflow_super_arg_field_string__listen(super.a, super.b);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:270:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__listen(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__listen() async {
  p('fixture.dart:278:14 flow_super_arg_field_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Baseflow_super_arg_field_string__awaitfor {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__awaitfor(this.a, this.b);
}

class Derivedflow_super_arg_field_string__awaitfor extends Baseflow_super_arg_field_string__awaitfor {
  Derivedflow_super_arg_field_string__awaitfor(super.a, super.b);
}

Future<void> flow_super_arg_field_string__awaitfor() async {
  p('fixture.dart:299:14 flow_super_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Derivedflow_super_arg_field_string__awaitfor(a, "").a;
    sinkString(r);
  }
}

class Basectrl_2__await {
  final String a;
  final String b;
  Basectrl_2__await(this.a, this.b);
}

class Derivedctrl_2__await extends Basectrl_2__await {
  Derivedctrl_2__await(super.a, super.b);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:321:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__await(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:329:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Basectrl_2__then {
  final String a;
  final String b;
  Basectrl_2__then(this.a, this.b);
}

class Derivedctrl_2__then extends Basectrl_2__then {
  Derivedctrl_2__then(super.a, super.b);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:345:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__then(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:353:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Basectrl_2__listen {
  final String a;
  final String b;
  Basectrl_2__listen(this.a, this.b);
}

class Derivedctrl_2__listen extends Basectrl_2__listen {
  Derivedctrl_2__listen(super.a, super.b);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:370:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__listen(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:378:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Basectrl_2__awaitfor {
  final String a;
  final String b;
  Basectrl_2__awaitfor(this.a, this.b);
}

class Derivedctrl_2__awaitfor extends Basectrl_2__awaitfor {
  Derivedctrl_2__awaitfor(super.a, super.b);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:399:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Derivedctrl_2__awaitfor(a, "").a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field__await': flow_super_arg_field__await, 'flow_super_arg_field__then': flow_super_arg_field__then, 'flow_super_arg_field__listen': flow_super_arg_field__listen, 'flow_super_arg_field__awaitfor': flow_super_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_super_arg_field_string__await': flow_super_arg_field_string__await, 'flow_super_arg_field_string__then': flow_super_arg_field_string__then, 'flow_super_arg_field_string__listen': flow_super_arg_field_string__listen, 'flow_super_arg_field_string__awaitfor': flow_super_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
