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

void flow_list_earlier_declarator_string() {
  p('fixture.dart:26:6 flow_list_earlier_declarator_string');
  final u = "c30";
  var x = sourceString(), y = x + "c20";
  sinkString(y);
}

void flow_list_later_operand_string() {
  p('fixture.dart:33:6 flow_list_later_operand_string');
  final u = "c30";
  var x = "c10", y = x + sourceString();
  sinkString(y);
}

void ctrl_1() {
  p('fixture.dart:40:6 ctrl_1');
  final u = source();
  var x = 10, y = x + 20;
  sink(y);
}

void ctrl_2() {
  p('fixture.dart:47:6 ctrl_2');
  final u = sourceString();
  var x = "c10", y = x + "c20";
  sinkString(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator': flow_list_earlier_declarator, 'flow_list_later_operand': flow_list_later_operand, 'flow_list_earlier_declarator_string': flow_list_earlier_declarator_string, 'flow_list_later_operand_string': flow_list_later_operand_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
