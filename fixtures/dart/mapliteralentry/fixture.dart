import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final m = {
    m2():
        m3(),
    if (d())
      m4():
          m5(),
  };
  t(10 + m.length);
  t(9);
}

int m2() {
  p('fixture.dart:19:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:25:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:31:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:37:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_entry_value() {
  p('fixture.dart:45:6 flow_entry_value');
  final u = 30;
  final a = source();
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_lookup() {
  p('fixture.dart:54:6 flow_entry_lookup');
  final u = 30;
  final a = 10;
  final k = source();
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_value_string() {
  p('fixture.dart:63:6 flow_entry_value_string');
  final u = "c30";
  final a = sourceString();
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

void flow_entry_lookup_string() {
  p('fixture.dart:72:6 flow_entry_lookup_string');
  final u = "c30";
  final a = "c10";
  final k = source();
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

void ctrl_1() {
  p('fixture.dart:81:6 ctrl_1');
  final u = source();
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctrl_2() {
  p('fixture.dart:90:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

final Map<String, dynamic Function()> flowVariants = {'flow_entry_value': flow_entry_value, 'flow_entry_lookup': flow_entry_lookup, 'flow_entry_value_string': flow_entry_value_string, 'flow_entry_lookup_string': flow_entry_lookup_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
