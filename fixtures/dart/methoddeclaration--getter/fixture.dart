import 'package:rivus_bench_rt/rt.dart';

class Box {
  int _n = 0;

  int get n {
    p('fixture.dart:6:11 Box.n');
    t(2);
    return _n;
  }

  int get twice => _n * 2; // @p 19-25 fixture.dart:12:11 Box.twice

  @override
  String toString() {
    p('fixture.dart:15:10 Box.toString');
    t(3);
    return 'box';
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  final b = Box();
  final x = b.n;
  if (d()) {
    final y = b.twice;
  }
  final s = 'is $b';
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gtflow_getter_field_result {
  int s = 0;
  int get g {
    p('fixture.dart:38:11 Gtflow_getter_field_result.g');
    return s;
  }
}

void flow_getter_field_result() {
  p('fixture.dart:44:6 flow_getter_field_result');
  final a = source();
  final u = 20;
  final o = Gtflow_getter_field_result();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtflow_getter_field_result_string {
  String s = "";
  String get g {
    p('fixture.dart:56:14 Gtflow_getter_field_result_string.g');
    return s;
  }
}

void flow_getter_field_result_string() {
  p('fixture.dart:62:6 flow_getter_field_result_string');
  final a = sourceString();
  final u = "c20";
  final o = Gtflow_getter_field_result_string();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

class Gtctrl_1 {
  int s = 0;
  int get g {
    p('fixture.dart:74:11 Gtctrl_1.g');
    return s;
  }
}

void ctrl_1() {
  p('fixture.dart:80:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Gtctrl_1();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtctrl_2 {
  String s = "";
  String get g {
    p('fixture.dart:92:14 Gtctrl_2.g');
    return s;
  }
}

void ctrl_2() {
  p('fixture.dart:98:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final o = Gtctrl_2();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result': flow_getter_field_result, 'flow_getter_field_result_string': flow_getter_field_result_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
