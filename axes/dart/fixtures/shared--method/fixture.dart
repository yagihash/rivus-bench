import 'package:rivus_bench_rt/rt.dart';

// shared--method: for each type a flow function and its control, which differs from it in one line.

class RegInt {
  int _v;
  RegInt(this._v);
  void set(int v) {
    p('fixture.dart:8:8 RegInt.set');
    _v = v;
  }

  int get() {
    p('fixture.dart:13:7 RegInt.get');
    return _v;
  }
}

final _sharedInt = RegInt(20);

RegInt sharedInt() {
  p('fixture.dart:21:8 sharedInt');
  return _sharedInt;
}

RegInt freshInt() {
  p('fixture.dart:26:8 freshInt');
  return RegInt(30);
}

void flow_int() {
  p('fixture.dart:31:6 flow_int');
  sharedInt().set(source());
  sink(sharedInt().get());
}

void ctrl_int() {
  p('fixture.dart:37:6 ctrl_int');
  sharedInt().set(source());
  sink(freshInt().get());
}

class RegString {
  String _v;
  RegString(this._v);
  void set(String v) {
    p('fixture.dart:46:8 RegString.set');
    _v = v;
  }

  String get() {
    p('fixture.dart:51:10 RegString.get');
    return _v;
  }
}

final _sharedString = RegString('c20');

RegString sharedString() {
  p('fixture.dart:59:11 sharedString');
  return _sharedString;
}

RegString freshString() {
  p('fixture.dart:64:11 freshString');
  return RegString('c30');
}

void flow_string() {
  p('fixture.dart:69:6 flow_string');
  sharedString().set(sourceString());
  sinkString(sharedString().get());
}

void ctrl_string() {
  p('fixture.dart:75:6 ctrl_string');
  sharedString().set(sourceString());
  sinkString(freshString().get());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
