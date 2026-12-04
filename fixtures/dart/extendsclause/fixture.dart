import '../../../harness/rt/dart/rt.dart';

class Base {
  int v = 1;

  Base() {
    final $a = p('fixture.dart:6:3 Base'); try {
    t(2);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int m() {
    final $a = p('fixture.dart:11:7 Base.m'); try {
    t(3);
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get g {
    final $a = p('fixture.dart:17:11 Base.g'); try {
    t(4);
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Sub extends Base {
  int w = 2;

  Sub() {
    final $a = p('fixture.dart:27:3 Sub'); try {
    t(5);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  @override
  int m() {
    final $a = p('fixture.dart:33:7 Sub.m'); try {
    t(6);
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:40:6 fixture'); try {
  t(1);
  // Virtual dispatch: the static type is Base, the object decides.
  Base b = Base();
  if (d()) {
    b = Sub();
  }
  b.m();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
