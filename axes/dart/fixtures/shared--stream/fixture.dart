import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// shared--stream: for each type a flow function and its control, which differs from it in one line.

final StreamController<int> aInt = StreamController<int>.broadcast(sync: true);
final StreamController<int> bInt = StreamController<int>.broadcast(sync: true);

Future<void> flow_int() async {
  p('fixture.dart:9:14 flow_int');
  late int got;
  final sub = aInt.stream.listen((v) {
    p('fixture.dart:12:34 func-lit');
    got = v;
  });
  aInt.add(source());
  bInt.add(20);
  await sub.cancel();
  sink(got);
}

Future<void> ctrl_int() async {
  p('fixture.dart:22:14 ctrl_int');
  late int got;
  final sub = bInt.stream.listen((v) {
    p('fixture.dart:25:34 func-lit');
    got = v;
  });
  aInt.add(source());
  bInt.add(20);
  await sub.cancel();
  sink(got);
}

final StreamController<String> aString = StreamController<String>.broadcast(sync: true);
final StreamController<String> bString = StreamController<String>.broadcast(sync: true);

Future<void> flow_string() async {
  p('fixture.dart:38:14 flow_string');
  late String got;
  final sub = aString.stream.listen((v) {
    p('fixture.dart:41:37 func-lit');
    got = v;
  });
  aString.add(sourceString());
  bString.add('c20');
  await sub.cancel();
  sinkString(got);
}

Future<void> ctrl_string() async {
  p('fixture.dart:51:14 ctrl_string');
  late String got;
  final sub = bString.stream.listen((v) {
    p('fixture.dart:54:37 func-lit');
    got = v;
  });
  aString.add(sourceString());
  bString.add('c20');
  await sub.cancel();
  sinkString(got);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
