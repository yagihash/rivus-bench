import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  int x = 0;
  for (x in [1, 2]) {
    t(2);
    if (d()) {
      t(3);
    }
  }
  t(4 + x);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_foreachid_first() {
  p('fixture.dart:19:6 flow_foreachid_first');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [source(), 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void flow_foreachid_second() {
  p('fixture.dart:32:6 flow_foreachid_second');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [10, source()]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void flow_foreachid_cond() {
  p('fixture.dart:45:6 flow_foreachid_cond');
  final c = source();
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void flow_foreachid_first_string() {
  p('fixture.dart:58:6 flow_foreachid_first_string');
  final c = 30;
  final u = "c40";
  var e = "";
  for (e in [sourceString(), "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

void flow_foreachid_second_string() {
  p('fixture.dart:71:6 flow_foreachid_second_string');
  final c = 30;
  final u = "c40";
  var e = "";
  for (e in ["c10", sourceString()]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

void flow_foreachid_cond_string() {
  p('fixture.dart:84:6 flow_foreachid_cond_string');
  final c = source();
  final u = "c40";
  var e = "";
  for (e in ["c10", "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

void ctrl_1() {
  p('fixture.dart:97:6 ctrl_1');
  final c = 30;
  final u = source();
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void ctrl_2() {
  p('fixture.dart:110:6 ctrl_2');
  final c = 30;
  final u = sourceString();
  var e = "";
  for (e in ["c10", "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachid_first': flow_foreachid_first, 'flow_foreachid_second': flow_foreachid_second, 'flow_foreachid_cond': flow_foreachid_cond, 'flow_foreachid_first_string': flow_foreachid_first_string, 'flow_foreachid_second_string': flow_foreachid_second_string, 'flow_foreachid_cond_string': flow_foreachid_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
