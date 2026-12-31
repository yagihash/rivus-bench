import 'dart:convert';
import 'package:rivus_bench_rt/rt.dart';

// callback--reviver-codec: for each type a flow function and two controls, each of which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final s = source();
  final k = 20;
  final j = jsonEncode({'a': s, 'b': k});
  JsonCodec(reviver: (key, v) {
    p('fixture.dart:11:22 func-lit');
    if (key == 'a') {
      sink(v as int);
    }
    return v;
  }).decode(j);
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final s = source();
  final k = 20;
  final j = jsonEncode({'a': k, 'b': k});
  JsonCodec(reviver: (key, v) {
    p('fixture.dart:25:22 func-lit');
    if (key == 'a') {
      sink(v as int);
    }
    return v;
  }).decode(j);
}

void ctrl2_int() {
  p('fixture.dart:34:6 ctrl2_int');
  final s = source();
  final k = 20;
  final j = jsonEncode({'a': k, 'b': s});
  JsonCodec(reviver: (key, v) {
    p('fixture.dart:39:22 func-lit');
    if (key == 'a') {
      sink(v as int);
    }
    return v;
  }).decode(j);
}

void flow_string() {
  p('fixture.dart:48:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final j = jsonEncode({'a': s, 'b': k});
  JsonCodec(reviver: (key, v) {
    p('fixture.dart:53:22 func-lit');
    if (key == 'a') {
      sinkString(v as String);
    }
    return v;
  }).decode(j);
}

void ctrl_string() {
  p('fixture.dart:62:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final j = jsonEncode({'a': k, 'b': k});
  JsonCodec(reviver: (key, v) {
    p('fixture.dart:67:22 func-lit');
    if (key == 'a') {
      sinkString(v as String);
    }
    return v;
  }).decode(j);
}

void ctrl2_string() {
  p('fixture.dart:76:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final j = jsonEncode({'a': k, 'b': s});
  JsonCodec(reviver: (key, v) {
    p('fixture.dart:81:22 func-lit');
    if (key == 'a') {
      sinkString(v as String);
    }
    return v;
  }).decode(j);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
