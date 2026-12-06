import 'package:rivus_bench_rt/rt.dart';

// A plain enum: constants only, no members of its own.
enum Color { red, green }

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
  final c = d() ? Color.red : Color.green;
  if (c == Color.red) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Shadeflow_enum_values_select { lo, hi }

void flow_enum_values_select() {
  p('fixture.dart:22:6 flow_enum_values_select');
  final a = source();
  final u = 20;
  final r = Shadeflow_enum_values_select.values[a & 1].index;
  sink(r);
}

enum Shadectrl_1 { lo, hi }

void ctrl_1() {
  p('fixture.dart:32:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Shadectrl_1.values[a & 1].index;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_values_select': flow_enum_values_select, 'ctrl_1': ctrl_1};
