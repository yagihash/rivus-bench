import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final r = (
    m2(),
    d() ? 1 : 2,
  );
  if (r.$2 == 1) {
    t(3);
  } else {
    t(4);
  }
  t(9);
}

int m2() {
  p('fixture.dart:20:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_record_first() {
  p('fixture.dart:28:6 flow_record_first');
  final u = 30;
  final a = source();
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void flow_record_second() {
  p('fixture.dart:37:6 flow_record_second');
  final u = 30;
  final a = 10;
  final b = source();
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void flow_record_first_string() {
  p('fixture.dart:46:6 flow_record_first_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final r = (a, b);
  sinkString(r.$1 * 2 + r.$2);
}

void flow_record_second_string() {
  p('fixture.dart:55:6 flow_record_second_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final r = (a, b);
  sinkString(r.$1 * 2 + r.$2);
}

void ctrl_1() {
  p('fixture.dart:64:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void ctrl_2() {
  p('fixture.dart:73:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final r = (a, b);
  sinkString(r.$1 * 2 + r.$2);
}

final Map<String, dynamic Function()> flowVariants = {'flow_record_first': flow_record_first, 'flow_record_second': flow_record_second, 'flow_record_first_string': flow_record_first_string, 'flow_record_second_string': flow_record_second_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
