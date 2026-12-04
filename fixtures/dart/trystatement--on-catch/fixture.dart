import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // The third throw has no clause that takes a double: the run ends with the throw.
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    if (d()) {
      throw 'a';
    }
    if (d()) {
      throw 1.5;
    }
    t(3);
  } on int {
    t(4);
  } on String catch (e) {
    t(5);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_thrown_param() {
  final $a = p('fixture.dart:29:6 flow_thrown_param'); try {
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw source();
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_thrown_skip() {
  final $a = p('fixture.dart:44:6 flow_thrown_skip'); try {
  var x = source();
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_thrown_cond() {
  final $a = p('fixture.dart:59:6 flow_thrown_cond'); try {
  var x = 10;
  final c = source();
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:74:6 ctrl_1'); try {
  var x = 10;
  final c = 30;
  final u = source();
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param': flow_thrown_param, 'flow_thrown_skip': flow_thrown_skip, 'flow_thrown_cond': flow_thrown_cond, 'ctrl_1': ctrl_1};
