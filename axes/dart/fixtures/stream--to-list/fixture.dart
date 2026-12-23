import 'package:rivus_bench_rt/rt.dart';

// stream--to-list: for each type a flow function and its control, which differs from it in one line.

class MsgInt {
  final int val;
  final int fixed;
  MsgInt(this.val, this.fixed);
}

Future<void> flow_int() async {
  p('fixture.dart:11:14 flow_int');
  final Stream<MsgInt> s = Stream.fromIterable([MsgInt(source(), 20)]);
  final all = await s.toList();
  sink(all[0].val);
}

Future<void> ctrl_int() async {
  p('fixture.dart:18:14 ctrl_int');
  final Stream<MsgInt> s = Stream.fromIterable([MsgInt(source(), 20)]);
  final all = await s.toList();
  sink(all[0].fixed);
}

class MsgString {
  final String val;
  final String fixed;
  MsgString(this.val, this.fixed);
}

Future<void> flow_string() async {
  p('fixture.dart:31:14 flow_string');
  final Stream<MsgString> s = Stream.fromIterable([MsgString(sourceString(), 'c20')]);
  final all = await s.toList();
  sinkString(all[0].val);
}

Future<void> ctrl_string() async {
  p('fixture.dart:38:14 ctrl_string');
  final Stream<MsgString> s = Stream.fromIterable([MsgString(sourceString(), 'c20')]);
  final all = await s.toList();
  sinkString(all[0].fixed);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
