import 'bench.dart';

void use0(Iterator<int> c) {
  c.moveNext();
  sink(0, c.current);
}

void s_use0(Iterator<String> c) {
  c.moveNext();
  sinkString(0, c.current);
}

void use1(Iterator<int> c) {
  c.moveNext();
  c.moveNext();
  sink(1, c.current);
}

void s_use1(Iterator<String> c) {
  c.moveNext();
  c.moveNext();
  sinkString(1, c.current);
}

void use2(Iterator<int> c) {
  var acc = 0;
  while (c.moveNext()) {
    acc += c.current;
  }
  sink(2, acc);
}

void s_use2(Iterator<String> c) {
  var acc = '';
  while (c.moveNext()) {
    acc += c.current;
  }
  sinkString(2, acc);
}

void use3(Iterator<int> c) {
  c.moveNext();
  sink(3, c.current);
}

void s_use3(Iterator<String> c) {
  c.moveNext();
  sinkString(3, c.current);
}

void use4(Iterator<int> c) {
  c.moveNext();
  c.moveNext();
  sink(4, c.current);
}

void s_use4(Iterator<String> c) {
  c.moveNext();
  c.moveNext();
  sinkString(4, c.current);
}
