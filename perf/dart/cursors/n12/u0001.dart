import 'bench.dart';

void use5(Iterator<int> c) {
  var acc = 0;
  while (c.moveNext()) {
    acc += c.current;
  }
  sink(5, acc);
}

void s_use5(Iterator<String> c) {
  var acc = '';
  while (c.moveNext()) {
    acc += c.current;
  }
  sinkString(5, acc);
}

void use6(Iterator<int> c) {
  c.moveNext();
  sink(6, c.current);
}

void s_use6(Iterator<String> c) {
  c.moveNext();
  sinkString(6, c.current);
}

void use7(Iterator<int> c) {
  c.moveNext();
  c.moveNext();
  sink(7, c.current);
}

void s_use7(Iterator<String> c) {
  c.moveNext();
  c.moveNext();
  sinkString(7, c.current);
}

void use8(Iterator<int> c) {
  var acc = 0;
  while (c.moveNext()) {
    acc += c.current;
  }
  sink(8, acc);
}

void s_use8(Iterator<String> c) {
  var acc = '';
  while (c.moveNext()) {
    acc += c.current;
  }
  sinkString(8, acc);
}

void use9(Iterator<int> c) {
  c.moveNext();
  sink(9, c.current);
}

void s_use9(Iterator<String> c) {
  c.moveNext();
  sinkString(9, c.current);
}
