import '../../../harness/rt/dart/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
class Box {
  final int n;
  Box(this.n) {
    final $a = p('fixture.dart:7:3 Box'); try {
    t(2);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Box.named(this.n) {
    final $a = p('fixture.dart:12:7 Box.named'); try {
    t(3);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Pair<T> {
  final T a;
  Pair(this.a) {
    final $a = p('fixture.dart:20:3 Pair'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:26:6 fixture'); try {
  t(1);
  // Torn-off constructors, called later: through a variable and by the SDK.
  var f = Box.new;
  var g = Box.named;
  var p = Pair<int>.new;
  var a = f(1);
  if (d()) {
    a = g(2);
  }
  var q = p(3);
  var xs = [5]
      .map(Box.new)
      .toList();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_tearoff_arg_field() {
  final $a = p('fixture.dart:46:6 flow_tearoff_arg_field'); try {
  final a = source();
  final u = 20;
  final f = Box.named;
  final r = f(a).n;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:55:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final f = Box.named;
  final r = f(a).n;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field': flow_tearoff_arg_field, 'ctrl_1': ctrl_1};
