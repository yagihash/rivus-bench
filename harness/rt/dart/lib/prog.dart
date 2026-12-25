// The runtime of the G15 programs, apart from rt.dart so that the runtime of the fixtures stays as it is. It uses
// the public API of rt.dart only.
//
// A program file imports this library: it exports the probe functions of rt.dart (p, pe, px, t, d) and adds a source and a sink per
// call site. The driver of a program is
//
//   Future<void> main(List<String> args) => runProgDriver(args, {'req-ok': reqOk}, ['r-id', 'r-name'], files: ['main.dart']);
//
// "--flows -1,6" is the pass loop ("--scenarios a,b" picks its scenarios): it writes one JSON document, the same shape as the Go driver (harness/rt/go/prog):
//
//   {"flows":{scenario:{source:[per value: [{"seq":[..],"sinks":[{"id":..,"val":..}]}]]}},"calls":{scenario:[call..]},"called":{scenario:[source..]}}
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'rt.dart';

export 'rt.dart' show p, pe, px, t, d;

String _active = ''; // the source of the current pass
int _value = 0; // its value
List<String> _ids = [];
List<Map<String, String>> _records = [];
Set<String> _called = {}; // the sources that the runs of the scenario under way called

int _constant(String id) {
  final k = _ids.indexOf(id);
  if (k < 0) throw StateError('prog: source "$id" is not one of the program\'s sources $_ids');
  return 10 * (k + 1);
}

/// The int source of the call site [id]: the pass value in the pass of this source, else the constant 10*(k+1) of the site.
int source(String id) {
  _called.add(id);
  return id == _active ? _value : _constant(id);
}

/// The string form of [source]: "src" and the decimal of the value.
String sourceString(String id) => 'src${source(id)}';

/// Records (id, v) for the sink at call site [id]; the value is the decimal of an int.
void sink(String id, int v) => _records.add({'id': id, 'val': '$v'});

/// [sink] for a string.
void sinkString(String id, String v) => _records.add({'id': id, 'val': v});

/// Walks all decision sequences of [f] like rt.dart's explore, with what the sinks got in each run; the all-false run is run again last
/// and must agree with the first (the isolation check).
Future<(List<Map<String, Object>>, List<Object>)> _explore(FutureOr<void> Function() f) async {
  final out = <Map<String, Object>>[];
  final calls = <Object>[];
  final seen = <String>{};
  Future<(Map<String, Object>, List<Object>)> one(List<bool> prefix) async {
    final r = await runSeq(prefix, () {
      _records = [];
      return f();
    });
    return ({'seq': r['answered']!, 'sinks': _records}, r['calls'] as List<Object>);
  }

  Future<void> walk(List<bool> prefix) async {
    final (run, cs) = await one(prefix);
    out.add(run);
    for (final c in cs) {
      if (seen.add(jsonEncode(c))) calls.add(c);
    }
    final ans = run['seq'] as List<bool>;
    for (var i = prefix.length; i < ans.length; i++) {
      await walk([...ans.sublist(0, i), true]);
    }
  }

  await walk([]);
  // Dart only (Go has no counterpart): let the event loop turn once, so a record that outlives its run is reported before the re-run.
  await checkLate();
  final (again, _) = await one([]);
  if (jsonEncode(out[0]) != jsonEncode(again)) {
    throw StateError('prog: isolation check failed: the all-false run differs between first and last (state leaks between runs)');
  }
  return (out, calls);
}

/// The pass loop: for each scenario, each source of [sources] and each value of [vals], it walks all decision sequences with that source
/// taking the value and every other source its own constant. [sources] are the ids of every source call site of the program.
Future<Map<String, Object>> runProg(Map<String, FutureOr<void> Function()> scenarios, List<String> sources, List<int> vals) async {
  _ids = [...sources]..sort();
  final flows = <String, Object>{};
  final calls = <String, Object>{};
  final called = <String, Object>{};
  for (final n in scenarios.keys.toList()..sort()) {
    final perSource = <String, Object>{};
    final log = <Object>[];
    final seen = <String>{};
    _called = {};
    for (final s in _ids) {
      final perValue = <Object>[];
      for (final v in vals) {
        _active = s;
        _value = v;
        try {
          final (runs, cs) = await _explore(scenarios[n]!);
          perValue.add(runs);
          for (final c in cs) {
            if (seen.add(jsonEncode(c))) log.add(c);
          }
        } catch (e) {
          throw StateError('$n (source $s = $v): $e');
        }
      }
      perSource[s] = perValue;
    }
    flows[n] = perSource;
    calls[n] = log;
    called[n] = _called.toList()..sort();
  }
  _active = '';
  return {'flows': flows, 'calls': calls, 'called': called};
}

/// The scenarios that the comma-separated [names] say; a name that is not a scenario is an error.
Map<String, FutureOr<void> Function()> _pick(Map<String, FutureOr<void> Function()> scenarios, String names) => {
      for (final n in names.split(',')) n: scenarios[n] ?? (throw StateError('prog: "$n" is not a scenario of the program')),
    };

/// The driver of a program: "--flows -1,6" runs the pass loop and writes the result; "--scenarios a,b" runs only those scenarios. On an error nothing goes to stdout; the message goes
/// to stderr, exit status 1 (also when [files] is empty). [files] are the program's files (below its directory), for the frames that count as the program's.
Future<void> runProgDriver(List<String> args, Map<String, FutureOr<void> Function()> scenarios, List<String> sources, {required List<String> files}) async {
  try {
    if (files.isEmpty) throw StateError('prog: files must list the program\'s files, the main file first');
    configureFiles(files);
    final i = args.indexOf('--flows');
    if (i < 0 || i + 1 >= args.length) throw StateError('prog: --flows <values> is required');
    final k = args.indexOf('--scenarios');
    if (k >= 0 && k + 1 >= args.length) throw StateError('prog: --scenarios needs <names>');
    final picked = k < 0 ? scenarios : _pick(scenarios, args[k + 1]);
    stdout.writeln(jsonEncode(await runProg(picked, sources, parseSources(args[i + 1]))));
  } catch (e) {
    stderr.writeln(e);
    exit(1);
  }
}
