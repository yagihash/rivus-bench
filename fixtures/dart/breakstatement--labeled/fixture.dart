import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  outer:
  for (var i = 0; i < 2; i++) {
    t(2);
    for (var j = 0; j < 2; j++) {
      t(3);
      if (d()) {
        break outer;
      }
      t(4);
    }
    t(5);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_break_inner() {
  p('fixture.dart:23:6 flow_break_inner');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = source();
    }
    x = 30;
  }
  sink(x);
}

void flow_break_outer_tail() {
  p('fixture.dart:41:6 flow_break_outer_tail');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = 20;
    }
    x = source();
  }
  sink(x);
}

void flow_break_outer_first() {
  p('fixture.dart:59:6 flow_break_outer_first');
  var x = source();
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void flow_break_outer_cond() {
  p('fixture.dart:77:6 flow_break_outer_cond');
  var x = 10;
  final c = source();
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void flow_break_inner_string() {
  p('fixture.dart:95:6 flow_break_inner_string');
  var x = "c10";
  final c = 40;
  final u = "c50";
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = sourceString();
    }
    x = "c30";
  }
  sinkString(x);
}

void flow_break_outer_tail_string() {
  p('fixture.dart:113:6 flow_break_outer_tail_string');
  var x = "c10";
  final c = 40;
  final u = "c50";
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = "c20";
    }
    x = sourceString();
  }
  sinkString(x);
}

void flow_break_outer_first_string() {
  p('fixture.dart:131:6 flow_break_outer_first_string');
  var x = sourceString();
  final c = 40;
  final u = "c50";
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = "c20";
    }
    x = "c30";
  }
  sinkString(x);
}

void flow_break_outer_cond_string() {
  p('fixture.dart:149:6 flow_break_outer_cond_string');
  var x = "c10";
  final c = source();
  final u = "c50";
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = "c20";
    }
    x = "c30";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:167:6 ctrl_1');
  var x = 10;
  final c = 40;
  final u = source();
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:185:6 ctrl_2');
  var x = "c10";
  final c = 40;
  final u = sourceString();
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        break outer;
      }
      x = "c20";
    }
    x = "c30";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_break_inner': flow_break_inner, 'flow_break_outer_tail': flow_break_outer_tail, 'flow_break_outer_first': flow_break_outer_first, 'flow_break_outer_cond': flow_break_outer_cond, 'flow_break_inner_string': flow_break_inner_string, 'flow_break_outer_tail_string': flow_break_outer_tail_string, 'flow_break_outer_first_string': flow_break_outer_first_string, 'flow_break_outer_cond_string': flow_break_outer_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
