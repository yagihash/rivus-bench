import '../../../harness/rt/dart/rt.dart';

// An enhanced enum: the constants pass arguments to a const constructor, and the body has members.
enum Level {
  low(1),
  high(5);

  const Level(this.rank);

  final int rank;

  int bump(int by) {
    final $a = p('fixture.dart:12:7 Level.bump'); try {
    t(2);
    return rank + by;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  String get label => px(p('fixture.dart:18:14 Level.label'), () => name);

  Level other() {
    final $a = p('fixture.dart:20:9 Level.other'); try {
    if (d()) {
      t(3);
      return low;
    }
    t(4);
    return high;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:31:6 fixture'); try {
  t(1);
  var l = d() ? Level.low : Level.high;
  final r = l.bump(1);
  // The getter and the method run on the constant that was picked.
  final s = l.label;
  l = l.other();
  if (l == Level.low) {
    t(5);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_enum_method_arg() {
  final $a = p('fixture.dart:47:6 flow_enum_method_arg'); try {
  final a = source();
  final u = 20;
  final l = Level.low;
  final r = l.bump(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:56:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final l = Level.low;
  final r = l.bump(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg': flow_enum_method_arg, 'ctrl_1': ctrl_1};
