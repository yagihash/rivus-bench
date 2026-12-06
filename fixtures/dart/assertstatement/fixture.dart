import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // With asserts off the condition is not evaluated at all, so d() is not called.
  assert(d());
  t(2);
  try {
    assert(d(), 'message');
    t(3);
  } catch (e) {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_assert_message() {
  p('fixture.dart:20:6 flow_assert_message');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), source());
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_pass() {
  p('fixture.dart:33:6 flow_assert_pass');
  var x = source();
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_cond() {
  p('fixture.dart:46:6 flow_assert_cond');
  var x = 10;
  final c = source();
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:59:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_assert_message': flow_assert_message, 'flow_assert_pass': flow_assert_pass, 'flow_assert_cond': flow_assert_cond, 'ctrl_1': ctrl_1};
