import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var (a, b) in [(1, 2), (3, 4)]) {
    t(2);
    if (d()) {
      t(3);
    }
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_foreachpat_second() {
  p('fixture.dart:17:6 flow_foreachpat_second');
  final l = [(10, source())];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
}

void flow_foreachpat_second_string() {
  p('fixture.dart:26:6 flow_foreachpat_second_string');
  final l = [("c10", sourceString())];
  final u = "c30";
  for (var (a, b) in l) {
    sinkString(b);
  }
}

void ctrl_1() {
  p('fixture.dart:35:6 ctrl_1');
  final l = [(10, 20)];
  final u = source();
  for (var (a, b) in l) {
    sink(b);
  }
}

void ctrl_2() {
  p('fixture.dart:44:6 ctrl_2');
  final l = [("c10", "c20")];
  final u = sourceString();
  for (var (a, b) in l) {
    sinkString(b);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachpat_second': flow_foreachpat_second, 'flow_foreachpat_second_string': flow_foreachpat_second_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
