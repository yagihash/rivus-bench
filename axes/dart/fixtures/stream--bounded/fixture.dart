import 'package:rivus_bench_rt/rt.dart';

// stream--bounded: for each type a flow function and its control, which differs from it in one line.

class MsgInt {
  final int val;
  final int fixed;
  MsgInt(this.val, this.fixed);
}

Future<E> takeInt<E extends MsgInt>(Stream<E> s) async {
  p('fixture.dart:11:11 takeInt');
  return await s.first;
}

Future<void> flow_int() async {
  p('fixture.dart:16:14 flow_int');
  final Stream<MsgInt> s = Stream.fromIterable([MsgInt(source(), 20)]);
  final m = await takeInt(s);
  sink(m.val);
}

Future<void> ctrl_int() async {
  p('fixture.dart:23:14 ctrl_int');
  final Stream<MsgInt> s = Stream.fromIterable([MsgInt(source(), 20)]);
  final m = await takeInt(s);
  sink(m.fixed);
}

class MsgString {
  final String val;
  final String fixed;
  MsgString(this.val, this.fixed);
}

Future<E> takeString<E extends MsgString>(Stream<E> s) async {
  p('fixture.dart:36:11 takeString');
  return await s.first;
}

Future<void> flow_string() async {
  p('fixture.dart:41:14 flow_string');
  final Stream<MsgString> s = Stream.fromIterable([MsgString(sourceString(), 'c20')]);
  final m = await takeString(s);
  sinkString(m.val);
}

Future<void> ctrl_string() async {
  p('fixture.dart:48:14 ctrl_string');
  final Stream<MsgString> s = Stream.fromIterable([MsgString(sourceString(), 'c20')]);
  final m = await takeString(s);
  sinkString(m.fixed);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
