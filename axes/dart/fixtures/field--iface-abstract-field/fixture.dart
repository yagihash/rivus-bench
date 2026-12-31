import 'package:rivus_bench_rt/rt.dart';

// field--iface-abstract-field: for each type a flow function and two controls, each of which differs from it in one line.

abstract class IInt {
  abstract final int data;
  abstract final int other;
}

class CInt implements IInt {
  final int _a;
  final int _b;
  CInt(this._a, this._b);
  int get data => _a; // @p 18-20 fixture.dart:14:11 CInt.data
  int get other => _b; // @p 19-21 fixture.dart:15:11 CInt.other
}

void flow_int() {
  p('fixture.dart:18:6 flow_int');
  final s = source();
  final k = 20;
  final IInt x = CInt(s, k);
  sink(x.data);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final s = source();
  final k = 20;
  final IInt x = CInt(k, s);
  sink(x.data);
}

void ctrl2_int() {
  p('fixture.dart:34:6 ctrl2_int');
  final s = source();
  final k = 20;
  final IInt x = CInt(s, k);
  sink(x.other);
}

abstract class IString {
  abstract final String data;
  abstract final String other;
}

class CString implements IString {
  final String _a;
  final String _b;
  CString(this._a, this._b);
  String get data => _a; // @p 21-23 fixture.dart:51:14 CString.data
  String get other => _b; // @p 22-24 fixture.dart:52:14 CString.other
}

void flow_string() {
  p('fixture.dart:55:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final IString x = CString(s, k);
  sinkString(x.data);
}

void ctrl_string() {
  p('fixture.dart:63:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final IString x = CString(k, s);
  sinkString(x.data);
}

void ctrl2_string() {
  p('fixture.dart:71:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final IString x = CString(s, k);
  sinkString(x.other);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
