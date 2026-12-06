import 'package:rivus_bench_rt/rt.dart';

class Tag {
  final int n;
  Tag(this.n);

  @override
  String toString() {
    p('fixture.dart:8:10 Tag.toString');
    t(2);
    return 'tag$n';
  }
}

int m3() {
  p('fixture.dart:15:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:21:5 m4');
  t(4);
  return 4;
}

void fixture() {
  p('fixture.dart:27:6 fixture');
  t(1);
  // toString() of the interpolated object runs when the string is built, in order.
  final a = Tag(1);
  final s = 'a $a b ${m3()} c';
  if (d()) {
    final u = '$a$a';
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Tagflow_to_string {
  final int n;
  Tagflow_to_string(this.n);
  @override
  String toString() {
    p('fixture.dart:45:10 Tagflow_to_string.toString');
    return 'tag$n';
  }
}

void flow_to_string() {
  p('fixture.dart:51:6 flow_to_string');
  final a = source();
  final u = 20;
  final o = Tagflow_to_string(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagflow_to_string_string {
  final String n;
  Tagflow_to_string_string(this.n);
  @override
  String toString() {
    p('fixture.dart:66:10 Tagflow_to_string_string.toString');
    return 'tag$n';
  }
}

void flow_to_string_string() {
  p('fixture.dart:72:6 flow_to_string_string');
  final a = sourceString();
  final u = "c20";
  final o = Tagflow_to_string_string(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagctrl_1 {
  final int n;
  Tagctrl_1(this.n);
  @override
  String toString() {
    p('fixture.dart:87:10 Tagctrl_1.toString');
    return 'tag$n';
  }
}

void ctrl_1() {
  p('fixture.dart:93:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Tagctrl_1(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagctrl_2 {
  final String n;
  Tagctrl_2(this.n);
  @override
  String toString() {
    p('fixture.dart:108:10 Tagctrl_2.toString');
    return 'tag$n';
  }
}

void ctrl_2() {
  p('fixture.dart:114:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final o = Tagctrl_2(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string': flow_to_string, 'flow_to_string_string': flow_to_string_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
