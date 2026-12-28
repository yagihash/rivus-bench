import 'package:rivus_bench_rt/rt.dart';

// late--finally: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  var s = 20;
  var y = 20;
  try {
    s = source();
  } finally {
    sink(s);
  }
}

void ctrl_int() {
  p('fixture.dart:16:6 ctrl_int');
  var s = 20;
  var y = 20;
  try {
    y = source();
  } finally {
    sink(s);
  }
}

void flow_string() {
  p('fixture.dart:27:6 flow_string');
  var s = 'c20';
  var y = 'c20';
  try {
    s = sourceString();
  } finally {
    sinkString(s);
  }
}

void ctrl_string() {
  p('fixture.dart:38:6 ctrl_string');
  var s = 'c20';
  var y = 'c20';
  try {
    y = sourceString();
  } finally {
    sinkString(s);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
