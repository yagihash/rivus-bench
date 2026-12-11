import 'package:rivus_bench_rt/rt.dart';

// branch--switch: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  var x = 20;
  switch (1) {
    case 1:
      x = source();
  }
  sink(x);
}

void ctrl_int() {
  p('fixture.dart:15:6 ctrl_int');
  var x = 20;
  switch (2) {
    case 1:
      x = source();
  }
  sink(x);
}

void flow_string() {
  p('fixture.dart:25:6 flow_string');
  var x = 'c20';
  switch (1) {
    case 1:
      x = sourceString();
  }
  sinkString(x);
}

void ctrl_string() {
  p('fixture.dart:35:6 ctrl_string');
  var x = 'c20';
  switch (2) {
    case 1:
      x = sourceString();
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
