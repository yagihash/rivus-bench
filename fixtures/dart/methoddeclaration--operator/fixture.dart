import 'package:rivus_bench_rt/rt.dart';

class Box {
  int _n = 0;

  Box operator +(Box o) {
    p('fixture.dart:6:7 Box.+');
    t(2);
    return Box().._n = _n + o._n;
  }

  bool operator ==(Object o) => o is Box && o._n == _n; // @p 32-54 fixture.dart:12:8 Box.==
}

void fixture() {
  p('fixture.dart:15:6 fixture');
  t(1);
  final b = Box();
  final c = b + Box();
  if (d()) {
    final e = b == c;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:30:16 Opflow_operator_receiver_field.+');
    return n + o;
  }
}

void flow_operator_receiver_field() {
  p('fixture.dart:36:6 flow_operator_receiver_field');
  final a = source();
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_operand_arg {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:49:16 Opflow_operator_operand_arg.+');
    return n + o;
  }
}

void flow_operator_operand_arg() {
  p('fixture.dart:55:6 flow_operator_operand_arg');
  final a = 10;
  final b = source();
  final u = 30;
  final o = Opflow_operator_operand_arg();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field_string {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:68:19 Opflow_operator_receiver_field_string.+');
    return n + o;
  }
}

void flow_operator_receiver_field_string() {
  p('fixture.dart:74:6 flow_operator_receiver_field_string');
  final a = sourceString();
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opflow_operator_operand_arg_string {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:87:19 Opflow_operator_operand_arg_string.+');
    return n + o;
  }
}

void flow_operator_operand_arg_string() {
  p('fixture.dart:93:6 flow_operator_operand_arg_string');
  final a = "c10";
  final b = sourceString();
  final u = "c30";
  final o = Opflow_operator_operand_arg_string();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opctrl_1 {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:106:16 Opctrl_1.+');
    return n + o;
  }
}

void ctrl_1() {
  p('fixture.dart:112:6 ctrl_1');
  final a = 10;
  final b = 20;
  final u = source();
  final o = Opctrl_1();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_2 {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:125:19 Opctrl_2.+');
    return n + o;
  }
}

void ctrl_2() {
  p('fixture.dart:131:6 ctrl_2');
  final a = "c10";
  final b = "c20";
  final u = sourceString();
  final o = Opctrl_2();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field': flow_operator_receiver_field, 'flow_operator_operand_arg': flow_operator_operand_arg, 'flow_operator_receiver_field_string': flow_operator_receiver_field_string, 'flow_operator_operand_arg_string': flow_operator_operand_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
