import 'package:rivus_bench_rt/rt.dart';

// bystander--text-alone: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(source());
  c.write(20);
  final got = b.toString();
  sink(int.parse(got));
}

void ctrl_int() {
  p('fixture.dart:15:6 ctrl_int');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(source());
  c.write(20);
  final got = c.toString();
  sink(int.parse(got));
}

void flow_string() {
  p('fixture.dart:25:6 flow_string');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(sourceString());
  c.write('c20');
  final got = b.toString();
  sinkString(got);
}

void ctrl_string() {
  p('fixture.dart:35:6 ctrl_string');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(sourceString());
  c.write('c20');
  final got = c.toString();
  sinkString(got);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
