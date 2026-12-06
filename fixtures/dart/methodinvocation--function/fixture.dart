import 'package:rivus_bench_rt/rt.dart';

// A call by name, with and without type arguments.
T first<T>(T a, T b) {
  p('fixture.dart:4:3 first');
  t(2);
  return a;
}

void fixture() {
  p('fixture.dart:10:6 fixture');
  t(1);
  var a = first<int>(1, 2);
  if (d()) {
    var b = first('a', 'b');
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfn(int a) {
  p('fixture.dart:22:5 idfn');
  return a;
}

void flow_fn_arg_result() {
  p('fixture.dart:27:6 flow_fn_arg_result');
  final u = 20;
  final a = source();
  final r = idfn(a);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:35:6 ctrl_1');
  final u = source();
  final a = 10;
  final r = idfn(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result': flow_fn_arg_result, 'ctrl_1': ctrl_1};
