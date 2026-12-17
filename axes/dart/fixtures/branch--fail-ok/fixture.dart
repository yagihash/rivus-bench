import 'dart:convert';
import 'package:rivus_bench_rt/rt.dart';

// branch--fail-ok: for each type a flow function and its control, which differs from it in one line.

int fetchInt(int v, bool ok) {
  p('fixture.dart:6:5 fetchInt');
  if (ok) {
    return v;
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
  final k = 20;
  try {
    passInt(v, false);
  } on Exception catch (_) {
    // the failure carries the source in its message; nothing reads it
  }
  final r1 = passInt(k, true);
  final r2 = passInt(v, true);
  sink(r2);
}

void ctrl_int() {
  p('fixture.dart:40:6 ctrl_int');
  final v = source();
  final k = 20;
  try {
    passInt(v, false);
  } on Exception catch (_) {
    // the failure carries the source in its message; nothing reads it
  }
  final r1 = passInt(k, true);
  final r2 = passInt(v, true);
  sink(r1);
}

String fetchString(String v, bool ok) {
  p('fixture.dart:54:8 fetchString');
  if (ok) {
    return v;
  }
  throw Exception('bad: ${jsonEncode(v)}');
}

String passString(String v, bool ok) {
  p('fixture.dart:62:8 passString');
  final r = fetchString(v, ok);
  return r;
}

String decString(Object e) {
  p('fixture.dart:68:8 decString');
  final s = e.toString();
  return jsonDecode(s.substring(s.indexOf('bad: ') + 5)) as String;
}

void flow_string() {
  p('fixture.dart:74:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  try {
    passString(v, false);
  } on Exception catch (_) {
    // the failure carries the source in its message; nothing reads it
  }
  final r1 = passString(k, true);
  final r2 = passString(v, true);
  sinkString(r2);
}

void ctrl_string() {
  p('fixture.dart:88:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  try {
    passString(v, false);
  } on Exception catch (_) {
    // the failure carries the source in its message; nothing reads it
  }
  final r1 = passString(k, true);
  final r2 = passString(v, true);
  sinkString(r1);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
