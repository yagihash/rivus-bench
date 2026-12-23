import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// shared--promise: for each type a flow function and its control, which differs from it in one line.

late Completer<int> aInt;
late Completer<int> bInt;

Future<void> flow_int() async {
  p('fixture.dart:9:14 flow_int');
  aInt = Completer<int>();
  bInt = Completer<int>();
  aInt.complete(source());
  bInt.complete(20);
  sink(await aInt.future);
}

Future<void> ctrl_int() async {
  p('fixture.dart:18:14 ctrl_int');
  aInt = Completer<int>();
  bInt = Completer<int>();
  aInt.complete(source());
  bInt.complete(20);
  sink(await bInt.future);
}

late Completer<String> aString;
late Completer<String> bString;

Future<void> flow_string() async {
  p('fixture.dart:30:14 flow_string');
  aString = Completer<String>();
  bString = Completer<String>();
  aString.complete(sourceString());
  bString.complete('c20');
  sinkString(await aString.future);
}

Future<void> ctrl_string() async {
  p('fixture.dart:39:14 ctrl_string');
  aString = Completer<String>();
  bString = Completer<String>();
  aString.complete(sourceString());
  bString.complete('c20');
  sinkString(await bString.future);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
