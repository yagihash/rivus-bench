import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final x = 'a' 'b';
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_joined() {
  p('fixture.dart:12:6 flow_joined');
  final a = source();
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void flow_joined_string() {
  p('fixture.dart:22:6 flow_joined_string');
  final a = sourceString();
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:32:6 ctrl_1');
  final a = 10;
  final u = source();
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:42:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined': flow_joined, 'flow_joined_string': flow_joined_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
