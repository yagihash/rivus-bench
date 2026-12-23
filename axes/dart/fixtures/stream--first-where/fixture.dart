import 'package:rivus_bench_rt/rt.dart';

// stream--first-where: for each type a flow function and its control, which differs from it in one line.

class MsgInt {
  final int val;
  final int fixed;
  MsgInt(this.val, this.fixed);
}

Future<void> flow_int() async {
  p('fixture.dart:11:14 flow_int');
  final Stream<MsgInt> s = Stream.fromIterable([MsgInt(source(), 20)]);
  final m = await s.firstWhere((x) => true); // @p 38-42 fixture.dart:14:32 func-lit
  sink(m.val);
}

Future<void> ctrl_int() async {
  p('fixture.dart:18:14 ctrl_int');
  final Stream<MsgInt> s = Stream.fromIterable([MsgInt(source(), 20)]);
  final m = await s.firstWhere((x) => true); // @p 38-42 fixture.dart:21:32 func-lit
  sink(m.fixed);
}

class MsgString {
  final String val;
  final String fixed;
  MsgString(this.val, this.fixed);
}

Future<void> flow_string() async {
  p('fixture.dart:31:14 flow_string');
  final Stream<MsgString> s = Stream.fromIterable([MsgString(sourceString(), 'c20')]);
  final m = await s.firstWhere((x) => true); // @p 38-42 fixture.dart:34:32 func-lit
  sinkString(m.val);
}

Future<void> ctrl_string() async {
  p('fixture.dart:38:14 ctrl_string');
  final Stream<MsgString> s = Stream.fromIterable([MsgString(sourceString(), 'c20')]);
  final m = await s.firstWhere((x) => true); // @p 38-42 fixture.dart:41:32 func-lit
  sinkString(m.fixed);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
