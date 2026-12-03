// The runtime of the generated Dart fixtures and their driver
// (docs/DESIGN.md §2.1, §2.2, §2.3, §2.4). SDK only, no packages.
//
// The driver of a fixture is
//
//   Future<void> main(List<String> args) => runDriver(args, fixture);
//
// It writes one JSON document and a newline to stdout, the same shape as the
// Go driver (harness/gen/driver.tmpl), and calls also carry "col":
//
//   {"mode":"explore"|"seq","runs":[{"answered":[..],"calls":[..],"end":"return"|"throw","marks":[..]}]}
//
// "--seq 1,0,1" runs that one sequence (for fresh_process rows). On an error
// nothing is written to stdout; the message goes to stderr, exit status 1.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

/// The number of d() calls above which a run is aborted with an error.
const int maxD = 8;

List<int> _marks = [];
List<bool> _seq = [];
int _cur = 0;
int _count = 0;
List<Map<String, Object>> _calls = [];
Set<String> _callSet = {};
String _fixtureFile = 'fixture.dart';

/// Appends a mark to the current run.
void t(int n) => _marks.add(n);

/// The next decision: seq[cur] if cur < seq.length, else false.
bool d() {
  final r = _cur < _seq.length ? _seq[_cur] : false;
  _cur++;
  _count++;
  return r;
}

final _frameRe = RegExp(r'^#\d+\s+(.*?)\s+\((.*):(\d+):(\d+)\)\s*$');

class _Frame {
  final String name, file;
  final int line, col;
  _Frame(this.name, this.file, this.line, this.col);
  bool get inFixture => file.split('/').last == _fixtureFile;
}

List<_Frame> _parse(String trace) {
  final out = <_Frame>[];
  for (final l in trace.split('\n')) {
    final m = _frameRe.firstMatch(l);
    if (m != null) {
      out.add(_Frame(m[1]!, m[2]!, int.parse(m[3]!), int.parse(m[4]!)));
    }
  }
  return out;
}

/// Drops `new `, `<anonymous closure>` and type arguments (§2.3).
String normalize(String name) {
  name = name.replaceAll('.<anonymous closure>', '').replaceAll('<anonymous closure>', '');
  final b = StringBuffer();
  var depth = 0;
  for (final r in name.runes) {
    final c = String.fromCharCode(r);
    if (c == '<') {
      depth++;
    } else if (c == '>') {
      depth--;
    } else if (depth == 0) {
      b.write(c);
    }
  }
  var s = b.toString();
  if (s.startsWith('new ')) s = s.substring(4);
  return s;
}

/// The call probe: the generated fixture calls it as the first statement of
/// every function it defines, with the callee id "<file>:<line>:<col> Name".
///
/// frames[0] is p, frames[1] the callee, frames[2] the caller. If the caller is
/// in the fixture file it is the site. Otherwise the site is the first fixture
/// frame above it, with via "std" and via_entry the frame just below that
/// (the function the fixture called). With no fixture frame at all (the driver
/// calls the entry) the call is recorded with file "" and line/col 0.
void p(String callee) {
  final fr = _parse(StackTrace.current.toString());
  final c = <String, Object>{'callee': callee, 'file': '', 'line': 0, 'col': 0};
  if (fr.length > 2 && fr[2].inFixture) {
    c['file'] = _fixtureFile;
    c['line'] = fr[2].line;
    c['col'] = fr[2].col;
  } else {
    for (var i = 3; i < fr.length; i++) {
      if (fr[i].inFixture) {
        c['file'] = _fixtureFile;
        c['line'] = fr[i].line;
        c['col'] = fr[i].col;
        c['via'] = 'std';
        c['via_entry'] = normalize(fr[i - 1].name);
        break;
      }
    }
  }
  if (_callSet.add(jsonEncode(c))) _calls.add(c);
}

/// One execution: marks, calls, end and the sequence really answered.
Future<Map<String, Object>> runSeq(List<bool> prefix, FutureOr<void> Function() f) async {
  _marks = [];
  _seq = prefix;
  _cur = 0;
  _count = 0;
  _calls = [];
  _callSet = {};
  final done = Completer<String>();
  void finish(String e) {
    if (!done.isCompleted) done.complete(e);
  }

  runZonedGuarded(() async {
    try {
      await f();
      finish('return');
    } catch (_) {
      finish('throw');
    }
  }, (e, s) => finish('throw'));
  final end = await done.future;
  if (_count > maxD) {
    throw StateError('rt: $_count d() calls in one run (limit $maxD)');
  }
  final answered = List<bool>.generate(_count, (i) => i < prefix.length ? prefix[i] : false);
  return {'answered': answered, 'calls': _calls, 'end': end, 'marks': _marks};
}

/// Parses "--seq" values such as "1,0,1"; the empty string is the empty sequence.
List<bool> parseSeq(String s) {
  if (s.isEmpty) return [];
  return s.split(',').map((x) {
    switch (x.trim()) {
      case '1':
        return true;
      case '0':
        return false;
    }
    throw FormatException('rt: bad decision "$x" in sequence "$s"');
  }).toList();
}

/// Walks the decision tree depth first (§2.1). The all-false run comes first
/// and is run again last; the results must be equal.
Future<List<Map<String, Object>>> explore(FutureOr<void> Function() f) async {
  final runs = <Map<String, Object>>[];
  Future<void> walk(List<bool> prefix) async {
    final r = await runSeq(prefix, f);
    runs.add(r);
    final ans = r['answered'] as List<bool>;
    for (var i = prefix.length; i < ans.length; i++) {
      await walk([...ans.sublist(0, i), true]);
    }
  }

  await walk([]);
  final again = await runSeq([], f);
  if (jsonEncode(runs[0]) != jsonEncode(again)) {
    throw StateError('rt: isolation check failed: the all-false run differs between first and last '
        '(state leaks between runs, in marks or calls; mark the fixture fresh_process)');
  }
  return runs;
}

/// The driver: explores, or runs one sequence given as `--seq 1,0,1`.
Future<void> runDriver(List<String> args, FutureOr<void> Function() entry,
    {String fixtureFile = 'fixture.dart'}) async {
  _fixtureFile = fixtureFile;
  try {
    var mode = 'explore';
    List<Map<String, Object>> runs;
    final i = args.indexOf('--seq');
    if (i >= 0) {
      mode = 'seq';
      runs = [await runSeq(parseSeq(i + 1 < args.length ? args[i + 1] : ''), entry)];
    } else {
      runs = await explore(entry);
    }
    stdout.writeln(jsonEncode({'mode': mode, 'runs': runs}));
  } catch (e) {
    stderr.writeln(e);
    exit(1);
  }
}
