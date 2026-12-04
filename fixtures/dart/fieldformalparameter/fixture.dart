import '../../../harness/rt/dart/rt.dart';

// A field formal parameter sets its field before the initializer list runs, so an entry
// of the list can read it; the default value is evaluated by the call, before the constructor.
class Ff {
  final int a;
  final int b;

  Ff([this.a = 7])
      : b = a + m3() {
    final $a = p('fixture.dart:9:3 Ff'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Ff.dflt([this.a = 8])
      : b = m2() {
    final $a = p('fixture.dart:15:6 Ff.dflt'); try {
    t(5);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:22:6 fixture'); try {
  t(1);
  var o = Ff(1);
  if (d()) {
    o = Ff.dflt();
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:32:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:38:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_formal_arg_field() {
  final $a = p('fixture.dart:46:6 flow_formal_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Ff(a).a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:54:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Ff(a).a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_formal_arg_field': flow_formal_arg_field, 'ctrl_1': ctrl_1};
