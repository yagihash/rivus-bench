import '../../../harness/rt/dart/rt.dart';

// The initializer list runs as written, after the field initializers of the class body and
// before the body; `this.a = ...` and `a = ...` are the same entry.
class Fi {
  int c = m2();
  final int a;
  final int b;

  Fi(int v)
      : a = m3(),
        this.b = d()
            ? m4()
            : v {
    final $a = p('fixture.dart:10:3 Fi'); try {
    t(5);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:20:6 fixture'); try {
  t(1);
  var o = Fi(1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:27:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:33:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m4() {
  final $a = p('fixture.dart:39:5 m4'); try {
  t(4);
  return 4;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_init_arg_field() {
  final $a = p('fixture.dart:47:6 flow_init_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Fi(a).b;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:55:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Fi(a).b;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field': flow_init_arg_field, 'ctrl_1': ctrl_1};
