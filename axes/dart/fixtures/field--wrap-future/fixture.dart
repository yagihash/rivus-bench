import 'package:rivus_bench_rt/rt.dart';

// field--wrap-future: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);
}

Future<void> flow_int() async {
  p('fixture.dart:11:14 flow_int');
  final xs = [ItmInt(source(), 20)];
  final f = Future.value(xs[0]);
  final e = await f;
  sink(e.a);
}

Future<void> ctrl_int() async {
  p('fixture.dart:19:14 ctrl_int');
  final xs = [ItmInt(source(), 20)];
  final f = Future.value(xs[0]);
  final e = await f;
  sink(e.b);
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);
}

Future<void> flow_string() async {
  p('fixture.dart:33:14 flow_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final f = Future.value(xs[0]);
  final e = await f;
  sinkString(e.a);
}

Future<void> ctrl_string() async {
  p('fixture.dart:41:14 ctrl_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final f = Future.value(xs[0]);
  final e = await f;
  sinkString(e.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
