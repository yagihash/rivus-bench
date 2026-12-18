import 'package:rivus_bench_rt/rt.dart';

// overwrite--fmt-cond: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  var x = source();
  final sb = StringBuffer();
  sb.write(x);
  final k = 0;
  if (k > 0) {
    x = 30;
  }
  sink(x);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  var x = source();
  final sb = StringBuffer();
  sb.write(x);
  final k = 1;
  if (k > 0) {
    x = 30;
  }
  sink(x);
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  var x = sourceString();
  final sb = StringBuffer();
  sb.write(x);
  final k = 0;
  if (k > 0) {
    x = 'c30';
  }
  sinkString(x);
}

void ctrl_string() {
  p('fixture.dart:41:6 ctrl_string');
  var x = sourceString();
  final sb = StringBuffer();
  sb.write(x);
  final k = 1;
  if (k > 0) {
    x = 'c30';
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
