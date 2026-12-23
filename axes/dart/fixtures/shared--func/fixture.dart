import 'package:rivus_bench_rt/rt.dart';

// shared--func: for each type a flow function and its control, which differs from it in one line.

class RegInt {
  int a, b;
  RegInt(this.a, this.b);
}

final _regInt = RegInt(20, 30);

void storeInt(int v) {
  p('fixture.dart:12:6 storeInt');
  _regInt.a = v;
}

int loadAInt() {
  p('fixture.dart:17:5 loadAInt');
  return _regInt.a;
}

int loadBInt() {
  p('fixture.dart:22:5 loadBInt');
  return _regInt.b;
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  storeInt(source());
  sink(loadAInt());
}

void ctrl_int() {
  p('fixture.dart:33:6 ctrl_int');
  storeInt(source());
  sink(loadBInt());
}

class RegString {
  String a, b;
  RegString(this.a, this.b);
}

final _regString = RegString('c20', 'c30');

void storeString(String v) {
  p('fixture.dart:46:6 storeString');
  _regString.a = v;
}

String loadAString() {
  p('fixture.dart:51:8 loadAString');
  return _regString.a;
}

String loadBString() {
  p('fixture.dart:56:8 loadBString');
  return _regString.b;
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  storeString(sourceString());
  sinkString(loadAString());
}

void ctrl_string() {
  p('fixture.dart:67:6 ctrl_string');
  storeString(sourceString());
  sinkString(loadBString());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
