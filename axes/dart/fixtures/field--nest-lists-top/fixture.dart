import 'package:rivus_bench_rt/rt.dart';

// field--nest-lists-top: for each type a flow function and its control, which differs from it in one line.

class GridInt {
  final int n;
  final List<List<int>> rows;
  GridInt(this.n, this.rows);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final g = GridInt(20, [[source(), 30]]);
  sink(g.rows[0][0]);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final g = GridInt(20, [[source(), 30]]);
  sink(g.n);
}

class GridString {
  final String n;
  final List<List<String>> rows;
  GridString(this.n, this.rows);
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final g = GridString('c20', [[sourceString(), 'c30']]);
  sinkString(g.rows[0][0]);
}

void ctrl_string() {
  p('fixture.dart:35:6 ctrl_string');
  final g = GridString('c20', [[sourceString(), 'c30']]);
  sinkString(g.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
