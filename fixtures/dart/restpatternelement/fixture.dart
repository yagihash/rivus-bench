import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The length decides: [x, y] needs exactly two elements, the rest element takes any number.
  final l = d() ? [1, 2] : [1, 2, 3];
  if (l case [var x, var y]) {
    t(2);
  } else if (l case [var x, ...var rest]) {
    if (rest.length > 1) {
      t(3);
    }
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_rest_take() {
  p('fixture.dart:20:6 flow_rest_take');
  final l = [10, source()];
  final u = 30;
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void flow_rest_take_string() {
  p('fixture.dart:29:6 flow_rest_take_string');
  final l = ["c10", sourceString()];
  final u = "c30";
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}

void ctrl_1() {
  p('fixture.dart:38:6 ctrl_1');
  final l = [10, 20];
  final u = source();
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void ctrl_2() {
  p('fixture.dart:47:6 ctrl_2');
  final l = ["c10", "c20"];
  final u = sourceString();
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_rest_take': flow_rest_take, 'flow_rest_take_string': flow_rest_take_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
