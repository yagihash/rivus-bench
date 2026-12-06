import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is && (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  // Short-circuit: the right operand runs only if the left one does not decide the result.
  if (d() && d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_then() {
  p('fixture.dart:23:6 flow_then');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = source();
  }
  sink(x);
}

void flow_skip() {
  p('fixture.dart:34:6 flow_skip');
  var x = source();
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void flow_short_circuit() {
  p('fixture.dart:45:6 flow_short_circuit');
  var x = 10;
  final c = source();
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void flow_then_string() {
  p('fixture.dart:56:6 flow_then_string');
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = sourceString();
  }
  sinkString(x);
}

void flow_skip_string() {
  p('fixture.dart:67:6 flow_skip_string');
  var x = sourceString();
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

void flow_short_circuit_string() {
  p('fixture.dart:78:6 flow_short_circuit_string');
  var x = "c10";
  final c = source();
  final u = "c40";
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:89:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:100:6 ctrl_2');
  var x = "c10";
  final c = 30;
  final u = sourceString();
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_then': flow_then, 'flow_skip': flow_skip, 'flow_short_circuit': flow_short_circuit, 'flow_then_string': flow_then_string, 'flow_skip_string': flow_skip_string, 'flow_short_circuit_string': flow_short_circuit_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
