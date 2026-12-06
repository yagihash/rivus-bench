import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // `final x` declares a variable that is new for each element.
  final fs = <Function>[];
  for (final x in [1, 2]) {
    fs.add(() {
      p('fixture.dart:9:12 func-lit');
      t(2 + x);
    });
    if (d()) {
      t(5);
    }
  }
  for (final f in fs) {
    f();
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_declared_element() {
  p('fixture.dart:25:6 flow_declared_element');
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

void flow_declared_element_string() {
  p('fixture.dart:36:6 flow_declared_element_string');
  final a = sourceString();
  final u = "c20";
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:47:6 ctrl_1');
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:58:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declared_element': flow_declared_element, 'flow_declared_element_string': flow_declared_element_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
