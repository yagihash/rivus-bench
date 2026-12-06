import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var a = 1, b = 2;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_list_earlier_declarator() {
  p('fixture.dart:12:6 flow_list_earlier_declarator');
  final u = 30;
  var x = source(), y = x + 20;
  sink(y);
}

void flow_list_later_operand() {
  p('fixture.dart:19:6 flow_list_later_operand');
  final u = 30;
  var x = 10, y = x + source();
  sink(y);
}

void ctrl_1() {
  p('fixture.dart:26:6 ctrl_1');
  final u = source();
  var x = 10, y = x + 20;
  sink(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator': flow_list_earlier_declarator, 'flow_list_later_operand': flow_list_later_operand, 'ctrl_1': ctrl_1};
