import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  final xs = [1, 2];
  for (final x in xs) {
    t(2);
    if (d()) {
      t(3);
      break;
    }
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_await_for_elem(int v) async* {
  final $a = p('fixture.dart:20:13 genflow_await_for_elem'); try {
  yield v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> flow_await_for_elem() async {
  final $a = p('fixture.dart:25:14 flow_await_for_elem'); try {
  final a = source();
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Stream<int> genctrl_1(int v) async* {
  final $a = p('fixture.dart:36:13 genctrl_1'); try {
  yield v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> ctrl_1() async {
  final $a = p('fixture.dart:41:14 ctrl_1'); try {
  final a = 10;
  final u = source();
  var r = 0;
  await for (final x in genctrl_1(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem': flow_await_for_elem, 'ctrl_1': ctrl_1};
