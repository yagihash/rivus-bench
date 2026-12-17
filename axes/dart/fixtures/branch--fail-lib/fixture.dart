import 'dart:convert';
import 'package:rivus_bench_rt/rt.dart';

// branch--fail-lib: for each type a flow function and its control, which differs from it in one line.

int fetchInt(int v, bool ok) {
  p('fixture.dart:6:5 fetchInt');
  if (ok) {
    return 30;
  }
  throw Exception('bad: ${jsonEncode(v)}');
}

int passInt(int v, bool ok) {
  p('fixture.dart:14:5 passInt');
  final r = fetchInt(v, ok);
  return r;
}

int decInt(Object e) {
  p('fixture.dart:20:5 decInt');
  final s = e.toString();
  return jsonDecode(s.substring(s.indexOf('bad: ') + 5)) as int;
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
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
  p('fixture.dart:39:6 ctrl_int');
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

String fetchString(String v, bool ok) {
  p('fixture.dart:52:8 fetchString');
  if (ok) {
    return 'c30';
  }
  throw Exception('bad: ${jsonEncode(v)}');
}

String passString(String v, bool ok) {
  p('fixture.dart:60:8 passString');
  final r = fetchString(v, ok);
  return r;
}

String decString(Object e) {
  p('fixture.dart:66:8 decString');
  final s = e.toString();
  return jsonDecode(s.substring(s.indexOf('bad: ') + 5)) as String;
}

void flow_string() {
  p('fixture.dart:72:6 flow_string');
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
  p('fixture.dart:85:6 ctrl_string');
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
