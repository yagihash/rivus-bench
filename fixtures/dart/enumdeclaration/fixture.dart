import '../../../harness/rt/dart/rt.dart';

// A plain enum: constants only, no members of its own.
enum Color { red, green }

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
  final c = d() ? Color.red : Color.green;
  if (c == Color.red) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}
