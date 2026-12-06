import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  if (d()) {
    t(2);
  } else if (d()) {
    t(3);
  } else {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_chain_then() {
  p('fixture.dart:18:6 flow_chain_then');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = source();
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_elseif() {
  p('fixture.dart:34:6 flow_chain_elseif');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = source();
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_else() {
  p('fixture.dart:50:6 flow_chain_else');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = source();
  }
  sink(x);
}

void flow_chain_cond() {
  p('fixture.dart:66:6 flow_chain_cond');
  int x;
  final c = source();
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_cond2() {
  p('fixture.dart:82:6 flow_chain_cond2');
  int x;
  final c = 40;
  final c2 = source();
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void flow_chain_then_string() {
  p('fixture.dart:98:6 flow_chain_then_string');
  String x;
  final c = 40;
  final c2 = 50;
  final u = "c60";
  if (c >= 0 && d()) {
    x = sourceString();
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

void flow_chain_elseif_string() {
  p('fixture.dart:114:6 flow_chain_elseif_string');
  String x;
  final c = 40;
  final c2 = 50;
  final u = "c60";
  if (c >= 0 && d()) {
    x = "c10";
  } else if (c2 >= 0 && d()) {
    x = sourceString();
  } else {
    x = "c30";
  }
  sinkString(x);
}

void flow_chain_else_string() {
  p('fixture.dart:130:6 flow_chain_else_string');
  String x;
  final c = 40;
  final c2 = 50;
  final u = "c60";
  if (c >= 0 && d()) {
    x = "c10";
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = sourceString();
  }
  sinkString(x);
}

void flow_chain_cond_string() {
  p('fixture.dart:146:6 flow_chain_cond_string');
  String x;
  final c = source();
  final c2 = 50;
  final u = "c60";
  if (c >= 0 && d()) {
    x = "c10";
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

void flow_chain_cond2_string() {
  p('fixture.dart:162:6 flow_chain_cond2_string');
  String x;
  final c = 40;
  final c2 = source();
  final u = "c60";
  if (c >= 0 && d()) {
    x = "c10";
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:178:6 ctrl_1');
  int x;
  final c = 40;
  final c2 = 50;
  final u = source();
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:194:6 ctrl_2');
  String x;
  final c = 40;
  final c2 = 50;
  final u = sourceString();
  if (c >= 0 && d()) {
    x = "c10";
  } else if (c2 >= 0 && d()) {
    x = "c20";
  } else {
    x = "c30";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_chain_then': flow_chain_then, 'flow_chain_elseif': flow_chain_elseif, 'flow_chain_else': flow_chain_else, 'flow_chain_cond': flow_chain_cond, 'flow_chain_cond2': flow_chain_cond2, 'flow_chain_then_string': flow_chain_then_string, 'flow_chain_elseif_string': flow_chain_elseif_string, 'flow_chain_else_string': flow_chain_else_string, 'flow_chain_cond_string': flow_chain_cond_string, 'flow_chain_cond2_string': flow_chain_cond2_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
