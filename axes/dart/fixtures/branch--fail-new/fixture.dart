import 'dart:convert';
import 'package:rivus_bench_rt/rt.dart';

// branch--fail-new: for each type a flow function and its control, which differs from it in one line.

class FailInt implements Exception {
  final String m;
  FailInt(this.m);

  @override
  String toString() {
    p('fixture.dart:11:10 FailInt.toString');
    return m;
  }
}

int fetchInt(int v, bool ok) {
  p('fixture.dart:17:5 fetchInt');
  if (ok) {
    return 30;
  }
  throw FailInt('bad: ${jsonEncode(v)}');
}

int passInt(int v, bool ok) {
  p('fixture.dart:25:5 passInt');
  final r = fetchInt(v, ok);
  return r;
}

int decInt(Object e) {
  p('fixture.dart:31:5 decInt');
  final s = e.toString();
  return jsonDecode(s.substring(s.indexOf('bad: ') + 5)) as int;
}

void flow_int() {
  p('fixture.dart:37:6 flow_int');
  final v = source();
  Object? err;
  try {
    passInt(v, false);
  } catch (e) {
    err = e;
  }
  final r = passInt(v, true);
  sink(decInt(err!));
}

void ctrl_int() {
  p('fixture.dart:50:6 ctrl_int');
  final v = source();
  Object? err;
  try {
    passInt(v, false);
  } catch (e) {
    err = e;
  }
  final r = passInt(v, true);
  sink(r);
}

class FailString implements Exception {
  final String m;
  FailString(this.m);

  @override
  String toString() {
    p('fixture.dart:68:10 FailString.toString');
    return m;
  }
}

String fetchString(String v, bool ok) {
  p('fixture.dart:74:8 fetchString');
  if (ok) {
    return 'c30';
  }
  throw FailString('bad: ${jsonEncode(v)}');
}

String passString(String v, bool ok) {
  p('fixture.dart:82:8 passString');
  final r = fetchString(v, ok);
  return r;
}

String decString(Object e) {
  p('fixture.dart:88:8 decString');
  final s = e.toString();
  return jsonDecode(s.substring(s.indexOf('bad: ') + 5)) as String;
}

void flow_string() {
  p('fixture.dart:94:6 flow_string');
  final v = sourceString();
  Object? err;
  try {
    passString(v, false);
  } catch (e) {
    err = e;
  }
  final r = passString(v, true);
  sinkString(decString(err!));
}

void ctrl_string() {
  p('fixture.dart:107:6 ctrl_string');
  final v = sourceString();
  Object? err;
  try {
    passString(v, false);
  } catch (e) {
    err = e;
  }
  final r = passString(v, true);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
