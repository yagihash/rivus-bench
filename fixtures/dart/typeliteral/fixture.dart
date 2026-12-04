import '../../../harness/rt/dart/rt.dart';

class A {}

class B extends A {}

class Gen<T> {
  Type get type => px(p('fixture.dart:8:12 Gen.type'), () => T);
}

void fixture() {
  final $a = p('fixture.dart:11:6 fixture'); try {
  t(1);
  // A type used as a value: it is compared and it decides a branch.
  final Type ty = d() ? A : B;
  if (ty == A) {
    t(2);
  } else {
    t(3);
  }
  // The type argument of an instance is read back as a type literal.
  Gen<Object> g = Gen<int>();
  if (d()) {
    g = Gen<String>();
  }
  if (g.type == int) {
    t(4);
  } else {
    t(5);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
