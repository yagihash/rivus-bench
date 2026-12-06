import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var n = 0;
  again:
  while (n < 2) {
    n++;
    t(2);
    if (d()) {
      continue again;
    }
    t(3);
    if (d()) {
      break again;
    }
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_labeled_after() {
  p('fixture.dart:25:6 flow_labeled_after');
  var x = 10;
  final c = 30;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = source();
  }
  sink(x);
}

void flow_labeled_break() {
  p('fixture.dart:40:6 flow_labeled_break');
  var x = source();
  final c = 30;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  sink(x);
}

void flow_labeled_cond() {
  p('fixture.dart:55:6 flow_labeled_cond');
  var x = 10;
  final c = source();
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  sink(x);
}

void flow_labeled_after_string() {
  p('fixture.dart:70:6 flow_labeled_after_string');
  var x = "c10";
  final c = 30;
  final u = "c40";
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = sourceString();
  }
  sinkString(x);
}

void flow_labeled_break_string() {
  p('fixture.dart:85:6 flow_labeled_break_string');
  var x = sourceString();
  final c = 30;
  final u = "c40";
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = "c20";
  }
  sinkString(x);
}

void flow_labeled_cond_string() {
  p('fixture.dart:100:6 flow_labeled_cond_string');
  var x = "c10";
  final c = source();
  final u = "c40";
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = "c20";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:115:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:130:6 ctrl_2');
  var x = "c10";
  final c = 30;
  final u = sourceString();
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = "c20";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_labeled_after': flow_labeled_after, 'flow_labeled_break': flow_labeled_break, 'flow_labeled_cond': flow_labeled_cond, 'flow_labeled_after_string': flow_labeled_after_string, 'flow_labeled_break_string': flow_labeled_break_string, 'flow_labeled_cond_string': flow_labeled_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
