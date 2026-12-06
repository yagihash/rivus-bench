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

void flow_assert_message_string() {
  p('fixture.dart:59:6 flow_assert_message_string');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    assert(c >= 0 && d(), sourceString());
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}

void flow_assert_pass_string() {
  p('fixture.dart:72:6 flow_assert_pass_string');
  var x = sourceString();
  final c = 30;
  final u = "c40";
  try {
    assert(c >= 0 && d(), "c20");
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}

void flow_assert_cond_string() {
  p('fixture.dart:85:6 flow_assert_cond_string');
  var x = "c10";
  final c = source();
  final u = "c40";
  try {
    assert(c >= 0 && d(), "c20");
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:98:6 ctrl_1');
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

void ctrl_2() {
  p('fixture.dart:111:6 ctrl_2');
  var x = "c10";
  final c = 30;
  final u = sourceString();
  try {
    assert(c >= 0 && d(), "c20");
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_assert_message': flow_assert_message, 'flow_assert_pass': flow_assert_pass, 'flow_assert_cond': flow_assert_cond, 'flow_assert_message_string': flow_assert_message_string, 'flow_assert_pass_string': flow_assert_pass_string, 'flow_assert_cond_string': flow_assert_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
