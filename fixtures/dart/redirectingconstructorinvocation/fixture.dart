import '../../../harness/rt/dart/rt.dart';

// A constructor with this(...) has no initializer list of its own and no body: its argument
// is evaluated, then the target constructor runs its list and its body.
class Rc {
  final int a;
  final int b;

  Rc(int v)
      : this.named(
          m2(),
          v);

  Rc.named(int x, int y)
      : a = m3(),
        b = x + y {
    final $a = p('fixture.dart:14:6 Rc.named'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:22:6 fixture'); try {
  t(1);
  var o = Rc(1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:29:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:35:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_redirect_arg_field() {
  final $a = p('fixture.dart:43:6 flow_redirect_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Rc(a).b;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:51:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Rc(a).b;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field': flow_redirect_arg_field, 'ctrl_1': ctrl_1};
