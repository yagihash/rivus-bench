import 'bench.dart';

void use10(Iterator<int> c) {
  c.moveNext();
  c.moveNext();
  sink(10, c.current);
}

void s_use10(Iterator<String> c) {
  c.moveNext();
  c.moveNext();
  sinkString(10, c.current);
}

void use11(Iterator<int> c) {
  var acc = 0;
  while (c.moveNext()) {
    acc += c.current;
  }
  sink(11, acc);
}

void s_use11(Iterator<String> c) {
  var acc = '';
  while (c.moveNext()) {
    acc += c.current;
  }
  sinkString(11, acc);
}
