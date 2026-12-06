import 'package:rivus_bench_rt/rt.dart';

// An enhanced enum: the constants pass arguments to a const constructor, and the body has members.
enum Level {
  low(1),
  high(5);

  const Level(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:12:7 Level.bump');
    t(2);
    return rank + by;
  }

  String get label => name; // @p 22-26 fixture.dart:18:14 Level.label

  Level other() {
    p('fixture.dart:20:9 Level.other');
    if (d()) {
      t(3);
      return low;
    }
    t(4);
    return high;
  }
}

void fixture() {
  p('fixture.dart:31:6 fixture');
  t(1);
  var l = d() ? Level.low : Level.high;
  final r = l.bump(1);
  // The getter and the method run on the constant that was picked.
  final s = l.label;
  l = l.other();
  if (l == Level.low) {
    t(5);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Lvflow_enum_method_arg {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:55:7 Lvflow_enum_method_arg.bump');
    return rank + by;
  }
}

void flow_enum_method_arg() {
  p('fixture.dart:61:6 flow_enum_method_arg');
  final a = source();
  final u = 20;
  final l = Lvflow_enum_method_arg.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvflow_enum_method_arg_string {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:78:10 Lvflow_enum_method_arg_string.bump');
    return rank + by;
  }
}

void flow_enum_method_arg_string() {
  p('fixture.dart:84:6 flow_enum_method_arg_string');
  final a = sourceString();
  final u = "c20";
  final l = Lvflow_enum_method_arg_string.low;
  final r = l.bump(a);
  sinkString(r);
}

enum Lvctrl_1 {
  low(0),
  high(-5);

  const Lvctrl_1(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:101:7 Lvctrl_1.bump');
    return rank + by;
  }
}

void ctrl_1() {
  p('fixture.dart:107:6 ctrl_1');
  final a = 10;
  final u = source();
  final l = Lvctrl_1.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvctrl_2 {
  low(""),
  high("mark");

  const Lvctrl_2(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:124:10 Lvctrl_2.bump');
    return rank + by;
  }
}

void ctrl_2() {
  p('fixture.dart:130:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final l = Lvctrl_2.low;
  final r = l.bump(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg': flow_enum_method_arg, 'flow_enum_method_arg_string': flow_enum_method_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
