import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A map pattern needs the key, and does not care about the other entries.
  final m = d() ? {'a': 1, 'b': 2} : {'b': 2};
  if (m case {'a': var v}) {
    if (v == 1) {
      t(2);
    }
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_mapentry_value() {
  p('fixture.dart:20:6 flow_mapentry_value');
  final m = {1: 10, 2: source()};
  final u = 30;
  if (m case {2: var v}) {
    sink(v);
  }
}

void flow_mapentry_value_string() {
  p('fixture.dart:29:6 flow_mapentry_value_string');
  final m = {1: "c10", 2: sourceString()};
  final u = "c30";
  if (m case {2: var v}) {
    sinkString(v);
  }
}

void ctrl_1() {
  p('fixture.dart:38:6 ctrl_1');
  final m = {1: 10, 2: 20};
  final u = source();
  if (m case {2: var v}) {
    sink(v);
  }
}

void ctrl_2() {
  p('fixture.dart:47:6 ctrl_2');
  final m = {1: "c10", 2: "c20"};
  final u = sourceString();
  if (m case {2: var v}) {
    sinkString(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_mapentry_value': flow_mapentry_value, 'flow_mapentry_value_string': flow_mapentry_value_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
