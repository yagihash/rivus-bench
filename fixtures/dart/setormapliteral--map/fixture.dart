import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  // Read in insertion order (a LinkedHashMap); the key is evaluated before its value.
  final m = {
    m2():
        m3(),
    m4():
        m5(),
  };
  for (final k in m.keys) {
    t(6 + k);
  }
  t(9);
}

int m2() {
  p('fixture.dart:21:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:27:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:33:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:39:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_map_value() {
  p('fixture.dart:47:6 flow_map_value');
  final u = 30;
  final a = source();
  final k = 20;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void flow_map_key() {
  p('fixture.dart:56:6 flow_map_key');
  final u = 30;
  final a = 10;
  final k = source();
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void flow_map_value_string() {
  p('fixture.dart:65:6 flow_map_value_string');
  final u = "c30";
  final a = sourceString();
  final k = 20;
  final m = {k & 1: a, 2: ""};
  sinkString(m[0] ?? "mark");
}

void flow_map_key_string() {
  p('fixture.dart:74:6 flow_map_key_string');
  final u = "c30";
  final a = "c10";
  final k = source();
  final m = {k & 1: a, 2: ""};
  sinkString(m[0] ?? "mark");
}

void ctrl_1() {
  p('fixture.dart:83:6 ctrl_1');
  final u = source();
  final a = 10;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void ctrl_2() {
  p('fixture.dart:92:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final k = 20;
  final m = {k & 1: a, 2: ""};
  sinkString(m[0] ?? "mark");
}

final Map<String, dynamic Function()> flowVariants = {'flow_map_value': flow_map_value, 'flow_map_key': flow_map_key, 'flow_map_value_string': flow_map_value_string, 'flow_map_key_string': flow_map_key_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
