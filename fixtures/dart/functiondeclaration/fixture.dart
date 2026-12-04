import '../../../harness/rt/dart/rt.dart';

int twice(int x) {
  final $a = p('fixture.dart:3:5 twice'); try {
  t(2);
  return x * 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void note() {
  final $a = p('fixture.dart:9:6 note'); try {
  t(3);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:14:6 fixture'); try {
  t(1);
  if (d()) {
    note();
  }
  var r = twice(4);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_fn_arg_return() {
  final $a = p('fixture.dart:26:6 flow_fn_arg_return'); try {
  int pass(int v) {
    final $a = p('fixture.dart:28:7 pass'); try {
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  final a = source();
  final u = 20;
  final r = pass(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:38:6 ctrl_1'); try {
  int pass(int v) {
    final $a = p('fixture.dart:40:7 pass'); try {
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  final a = 10;
  final u = source();
  final r = pass(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return': flow_fn_arg_return, 'ctrl_1': ctrl_1};
