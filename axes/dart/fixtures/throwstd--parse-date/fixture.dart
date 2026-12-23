import 'dart:convert';
import 'package:rivus_bench_rt/rt.dart';

// throwstd--parse-date: for each type a flow function and its control, which differs from it in one line.

int readInt(String s) {
  p('fixture.dart:6:5 readInt');
  return s.contains('!') ? jsonDecode(s.split('!')[1].split('\n')[0]) as int : 30;
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final v = source();
  try {
    DateTime.parse('!${jsonEncode(v)}');
  } on FormatException catch (e) {
    final got = e.source as String;
    sink(readInt(got));
  }
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final v = source();
  try {
    DateTime.parse('!${jsonEncode(v)}');
  } on FormatException catch (e) {
    final got = e.message;
    sink(readInt(got));
  }
}

String readString(String s) {
  p('fixture.dart:33:8 readString');
  return s.contains('!') ? jsonDecode(s.split('!')[1].split('\n')[0]) as String : 'c30';
}

void flow_string() {
  p('fixture.dart:38:6 flow_string');
  final v = sourceString();
  try {
    DateTime.parse('!${jsonEncode(v)}');
  } on FormatException catch (e) {
    final got = e.source as String;
    sinkString(readString(got));
  }
}

void ctrl_string() {
  p('fixture.dart:49:6 ctrl_string');
  final v = sourceString();
  try {
    DateTime.parse('!${jsonEncode(v)}');
  } on FormatException catch (e) {
    final got = e.message;
    sinkString(readString(got));
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
