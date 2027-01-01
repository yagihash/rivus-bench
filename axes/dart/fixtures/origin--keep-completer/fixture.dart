import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// origin--keep-completer: for each type a flow function and two controls, each of which differs from it in one line.

class RInt {
  Completer<int>? c;

  Completer<int> ask() {
    p('fixture.dart:9:18 RInt.ask');
    final x = Completer<int>();
    c = x;
    return x;
  }

  void reply(int v) {
    p('fixture.dart:16:8 RInt.reply');
    c!.complete(v);
  }
}

Future<void> flow_int() async {
  p('fixture.dart:22:14 flow_int');
  final r = RInt();
  final r2 = RInt();
  final x = r.ask();
  final x2 = r2.ask();
  final s = source();
  final k = 20;
  r.reply(s);
  r2.reply(k);
  sink(await x.future);
}

Future<void> ctrl_int() async {
  p('fixture.dart:35:14 ctrl_int');
  final r = RInt();
  final r2 = RInt();
  final x = r.ask();
  final x2 = r2.ask();
  final s = source();
  final k = 20;
  r.reply(s);
  r2.reply(k);
  sink(await x2.future);
}

Future<void> ctrl2_int() async {
  p('fixture.dart:48:14 ctrl2_int');
  final r = RInt();
  final r2 = RInt();
  final x = r.ask();
  final x2 = r2.ask();
  final s = source();
  final k = 20;
  r.reply(k);
  r2.reply(k);
  sink(await x.future);
}

class RString {
  Completer<String>? c;

  Completer<String> ask() {
    p('fixture.dart:64:21 RString.ask');
    final x = Completer<String>();
    c = x;
    return x;
  }

  void reply(String v) {
    p('fixture.dart:71:8 RString.reply');
    c!.complete(v);
  }
}

Future<void> flow_string() async {
  p('fixture.dart:77:14 flow_string');
  final r = RString();
  final r2 = RString();
  final x = r.ask();
  final x2 = r2.ask();
  final s = sourceString();
  final k = 'c20';
  r.reply(s);
  r2.reply(k);
  sinkString(await x.future);
}

Future<void> ctrl_string() async {
  p('fixture.dart:90:14 ctrl_string');
  final r = RString();
  final r2 = RString();
  final x = r.ask();
  final x2 = r2.ask();
  final s = sourceString();
  final k = 'c20';
  r.reply(s);
  r2.reply(k);
  sinkString(await x2.future);
}

Future<void> ctrl2_string() async {
  p('fixture.dart:103:14 ctrl2_string');
  final r = RString();
  final r2 = RString();
  final x = r.ask();
  final x2 = r2.ask();
  final s = sourceString();
  final k = 'c20';
  r.reply(k);
  r2.reply(k);
  sinkString(await x.future);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
