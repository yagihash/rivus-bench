import 'package:rivus_bench_rt/rt.dart';

// lookup--scan: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final es = [('a', source()), ('b', 20)];
  var out = 30;
  for (final e in es) {
    if (e.$1 == 'a') {
      out = e.$2;
    }
  }
  sink(out);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final es = [('a', source()), ('b', 20)];
  var out = 30;
  for (final e in es) {
    if (e.$1 == 'b') {
      out = e.$2;
    }
  }
  sink(out);
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final es = [('a', sourceString()), ('b', 'c20')];
  var out = 'c30';
  for (final e in es) {
    if (e.$1 == 'a') {
      out = e.$2;
    }
  }
  sinkString(out);
}

void ctrl_string() {
  p('fixture.dart:41:6 ctrl_string');
  final es = [('a', sourceString()), ('b', 'c20')];
  var out = 'c30';
  for (final e in es) {
    if (e.$1 == 'b') {
      out = e.$2;
    }
  }
  sinkString(out);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
