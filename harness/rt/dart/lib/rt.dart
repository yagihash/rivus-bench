// The runtime of the generated Dart fixtures and their driver. SDK only, no packages. The flow of the take as a whole (marks, d(), exploring, probes, activations, the cfg
// truth) is the doc of the Go package harness/truth; this header is what is Dart's own.
//
// The driver of a fixture is
//
//   Future<void> main(List<String> args) => runDriver(args, fixture);
//
// It writes one JSON document and a newline to stdout, the same shape as the
// Go driver (harness/gen/driver.tmpl), and calls also carry "col":
//
//   {"mode":"explore"|"seq","runs":[{"answered":[..],"calls":[..],"end":"return"|"throw","lines":[..],"marks":[..]}]}
//
// "lines" are the fixture lines of the t() calls, parallel to "marks".
//
// "--seq 1,0,1" runs that one sequence (for fresh_process rows). On an error
// nothing is written to stdout; the message goes to stderr, exit status 1.
//
// d() and the driver. The state is top-level, reached through a zone value. Uncaught exceptions are caught in the
// driver with runZonedGuarded and recorded as end "throw". An async fixture: the driver awaits the fixture's
// returned Future. `assert`: the truth is taken with --enable-asserts (the analyzer-style view, where `assert`
// is a branch to a throw); both modes are recorded when they differ: the cfg line always has `runs` from the
// asserts-enabled run (the primary truth), and only when the merged runs of the two modes differ it also has
// "modes":{"asserts":[runs],"no_asserts":[runs]}. A calls line seen in one mode only has "modes":["asserts"]
// or ["no_asserts"]. `_meta.json` has "asserts":"enabled". Each fixture is compiled once (`dart compile
// kernel`) and the kernel file is run in both modes (and once per sequence for fresh_process rows).
//
// Call sites. The probe p('<id>') captures StackTrace.current and parses it with a regular expression: Dart
// stack frames contain file:line:col, both for explicit and implicit calls (getter, setter, toString() in
// interpolation, call(), operators, async resumption points), with one exception: the frame of a `late`
// accessor that calls its initializer has no position (checked on the Dart 3 VM, source and kernel alike). The
// probe in an async function reports the resumption frame; the truth contains the entry call only. For a call
// made from inside the SDK, all frames of StackTrace.current are parsed and the first fixture frame is the
// site (`via: "std"`; see the doc of package harness/truth). The `site` and `stmt` of each implicit-call kind
// follow from the stack of the run and the source, never from a tool (the kinds themselves are docs/SPEC.md §3):
//
//   - lazy-init (the initializer of a `late` variable, and also of any top-level variable or static field, which
//     the VM initializes lazily at the first read through the same accessor frames): `site` is the read that
//     triggered the initializer (the first positioned fixture frame below the accessor frames); `stmt` is the
//     declaration: the run gives the line of the initializer expression, and the harness restores the column
//     of the declaration on that line, its `late` keyword if it has one, else its first token (the
//     declaration must be on that one line, else the harness fails). The initializer runs once, so the one call
//     has the first read as `site`. A local `late` variable has no accessor frame of its own, so its read has
//     no position at all (the nearest positioned frame would be wrong): the harness fails on it, and a table
//     row for it is n/a with that reason. Top-level and field `late` are observable.
//   - getter, setter, call (calling an object with call()), operator: `site` is the expression that the stack
//     reports (the name of the getter or setter, the `(` of call through its object, the operator token); no
//     `stmt`, the cause is the site itself.
//   - pattern-getter (a field of an object pattern, `A(x: var v)`, `A(:var v)`): the getter's `site` is the `:`
//     of the field, not its name (checked); no `stmt`.
//   - tostring: `site` is the string literal that is interpolated (the caller is the SDK, so `via: "std"`; no API
//     is called in the source, so no `via_entry` and `via_syntax: "interpolation"`); no `stmt`.
//   - std-callback: a fixture function that the SDK calls: a closure, a constructor tear-off, a comparator
//     (List.forEach, List.sort, toList on a mapped iterable), or the body of a `sync*` generator consumed by an
//     SDK function (o.toList(), `via_entry: "Iterable.toList"`). `site` is the call of the SDK function in the
//     fixture, `via: "std"`, `via_entry` is that SDK function; no `stmt`.
//   - dep-callback: a fixture function that the hosted dependency rb_hostdep calls (axes hostdep and throwdep). `site` is the call that
//     entered the dependency in the fixture, `via: "dep"`; no `stmt`. When the dependency calls the function after it
//     has suspended (hostdep--async), `site` is instead the `await` where the fixture function waits, not the call. It
//     is `dep` only when the frame just above the function is in the dependency: if std stands between the two, it is
//     `std`, which dep-callback does not claim.
//   - sync-star-iterate: the body of a `sync*` generator, which runs when a for-in asks the iterator for its
//     first element. `site` is the iterable of the loop, `via: "std"`, no `via_entry` (the source calls no API)
//     and `via_syntax: "sync-star-iteration"`; no `stmt`.
//   - await-for: the body of an `async*` generator, which runs when an `await for` listens to its stream. `site`
//     is the `await` of the loop; no `via`, no `stmt`.
//   - yield-star: the body of an `async*` generator that a `yield*` of another `async*` generator runs. `site` is
//     the `yield*`; no `via`, no `stmt`. It is only the async* case: in a `sync*` generator the inner body runs
//     from the SDK's iterator, so it is recorded like the outer one (std-callback at the consumer, or
//     sync-star-iterate under a for-in), with no yield-star edge.
//   - await-std: the body of an `async*` generator that an SDK stream consumer (`await s.toList()`) starts, or a
//     closure of the fixture that an SDK stream consumer calls while the function is suspended at its `await` (the
//     predicate of `Stream.firstWhere`), or the callback of a `.then` (the `then` context of the async combos).
//     The stack of the run ends at that `await`, so that is the `site`; `via: "std"`, `via_entry` is the consumer
//     (Stream.toList, Stream.firstWhere, Future.then, from the source); no `stmt`.
//   - Calling a generator (sync* / async*) is not itself a call edge: the call only creates the iterable or
//     stream, and the body runs later at the consumer. The edge recorded is the consumer's one above, never an
//     edge at the call that created it.
//     `yield*` of an iterable or stream held in a variable (a parameter, a local, a field) follows the same rule
//     as `yield* g(v)`: the site is where the body runs, not where the generator was called (async*: the outer
//     `yield*`; sync*: the consumer of the outer iterable, the for-in or the SDK consumer).
//   - super-ctor (the implicit super() of a generative constructor, also with super parameters): the callee is
//     the superclass constructor; no `via`. `site` and `stmt` are the subclass constructor's name in its
//     declaration (the part after the dot of a named one), or the class name when the class has no written
//     constructor; `stmt` is the same position as `site`, because the cause of the call is that constructor. The
//     frame of such a constructor has no position in the stack (only its name, `new Sub`), so the driver reports
//     the constructor (`ctor`, e.g. Sub, Sub.named) and the harness restores the position from the source (the
//     class declaration, then the first constructor declaration in its body). An explicit super(...) in an
//     initializer list has a position in the stack and stays an explicit call at it.
//   - redirect-ctor (the target of a redirecting factory): `site` is the creation expression that started it, at
//     the constructor's name (the part after the dot of a named one); no `via`, no `stmt`. A redirecting factory
//     has no body and no frame, so no function stands as its caller and the caller of the target is the function
//     that wrote the creation expression; this(...) and this.named(...) in a generative constructor are
//     explicit calls at their own position (fixture redirectingconstructorinvocation), and so are super(...)
//     and super.named(...), which call the superclass only (superconstructorinvocation).
//   - finally: not an implicit-call kind. The compiler copies the finally block to each exit, and a call in it
//     shows as an ordinary call at its own position (checked), so the truth records an explicit call there and
//     the control flow is in the cfg truth.
//   - Async resumption: not an edge (the entry call only, above).
//
// A call with no site. A function of the fixture that is entered with no fixture frame below it is the call of the function that
// the driver runs, and then the frame right below it is the runtime's (runSeq and prog.dart call that function themselves). Any
// other one was run by std from the event loop (the callback of Timer or of Future.whenComplete): it has no site, the harness
// would skip it like the driver's call and the calls truth would lose it, so the run fails (checkLate). Every Dart take runs its
// functions through p(), so this one rule holds all of them. The one exception is a call whose site the take reads from the
// fixture (docs/SPEC.md §3, `derived: "site"`: the listener of a default StreamController): the take names it with
// "--from-loop a,b".
//
// Callee ids and the ends of activations. The committed fixture has only the entry probe `p('<id>');` as the
// first statement of a body; a function written with `=>` is left as the template wrote it, with its probe
// recorded in a comment at the end of its line, `// @p <from>-<to> <id>` (the byte range of the expression in
// the line). take-truth adds the wrapper to a copy (harness/wrap): `final $a = p('<id>'); try {` as the first
// line of a body, `} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); }` in front of the
// body's closing brace, and `px(p('<id>'), () => <expr>)` around an expression body. The copy has the same
// line count; the columns after an edit on a line move, and the harness maps every call-site column back to the
// committed fixture (it subtracts the characters added before it on its line), so the truth holds positions of
// the committed fixture. A position inside text the wrapper added is an error.
//
// Which function a mark is in: the first fixture frame of StackTrace.current at each t() is written as `lines`
// in the driver output, and the harness finds the body by the probe line with strings and comments stripped
// and braces matched from it (harness/truth/dart.go, no analyzer).
//
// Static reads of the source (nothing here is observed). Everything above is taken from a run. Two things are
// read from the source with the pinned `analyzer` package instead (grammar/dart/bin), because a run cannot
// show them:
//
//   - via_entry of a call made from the SDK: the static type of the receiver and the method name
//     (harness/truth/dartstatic.go; see the doc of package harness/truth).
//   - the calls to constructors without a body (harness/truth/dart.go, BodilessCtorsFile).

import 'dart:async';
import 'dart:convert';
import 'dart:io';

/// The URI prefix of the frames of this runtime package.
const _rtPrefix = 'package:rivus_bench_rt/';

/// The URI prefix of the frames of the hosted dependency (harness/rt/dart-pubcache).
const _depPrefix = 'package:rb_hostdep/';

/// The number of d() calls above which a run is aborted with an error.
const int maxD = 8;

/// The state of one run. It is reached through a zone value, so a callback that
/// outlives its run (an unawaited future, a timer) still writes to its own run, finds
/// it ended and is reported instead of leaking into the next run.
class _Run {
  final int id;
  final List<bool> seq;
  final marks = <int>[];
  final lines = <int>[];
  final calls = <Map<String, Object>>[];
  final callSet = <String>{};
  final acts = <Map<String, Object>>[];
  final sinks = <int>[];
  final stringSinks = <String>[];
  final open = <String, int>{};
  int cur = 0, count = 0;
  bool ended = false;
  _Run(this.id, this.seq);
}

int _runIds = 0;
final Set<String> _late = {};
final Set<String> _fromLoop = {}; // the functions that std ran from the event loop (see [p])
Set<String> _claimed = {}; // those whose site an existing rule gives: "--from-loop"
String _fixtureFile = 'fixture.dart';
// The other files of a combo fixture (a part file, a library in a subdirectory), as paths below the fixture's directory:
// a frame in one of them is a fixture frame, and a call site there carries that path as its file.
List<String> _extraFiles = const [];
// A frame of another package has a `package:` URI instead of a path: the prefix of such a URI and the directory below the fixture's
// directory that holds that package's lib (G17: 'package:xmod_lib/' is 'lib/lib/'). The mapped path must be one of the extra files.
Map<String, String> _packageRoots = const {};

/// Sets the files of the program that a frame must be in to count as the program's (harness/rt/dart/lib/prog.dart): paths below the
/// directory of the main file, which is the first of them. runDriver does the same for a fixture.
void configureFiles(List<String> files) {
  _fixtureFile = files.first;
  _extraFiles = files.sublist(1);
}

/// The run the caller belongs to; null (and a recorded problem) if that run has
/// ended. Outside any run it is an error.
_Run? _current(String what) {
  final r = Zone.current[#rivusBenchRun];
  if (r is! _Run) throw StateError('rt: $what called outside a run');
  if (r.ended) {
    _late.add('$what called after run ${r.id} ended');
    return null;
  }
  return r;
}

/// Appends a mark to the current run, with the fixture line of the t() call: the first
/// fixture frame of the stack (the caller; a closure's own frame is that closure).
void t(int n) {
  final run = _current('t($n)');
  if (run == null) return;
  final fr = _parse(StackTrace.current.toString()).where((f) => f.inFixture);
  if (fr.isEmpty) throw StateError('rt: t($n) called from outside the fixture');
  run.marks.add(n);
  run.lines.add(fr.first.line);
}

/// The next decision: seq[cur] if cur < seq.length, else false.
bool d() {
  final run = _current('d()');
  if (run == null) return false;
  final r = run.cur < run.seq.length ? run.seq[run.cur] : false;
  run.cur++;
  run.count++;
  return r;
}

final _frameRe = RegExp(r'^#\d+\s+(.*?)\s+\((.*):(\d+):(\d+)\)\s*$');

class _Frame {
  final String name, file;
  final int line, col;
  _Frame(this.name, this.file, this.line, this.col);
  /// The path of the fixture file the frame is in (fixture.dart, or one of the extra files), else null.
  String? get rel {
    for (final e in _packageRoots.entries) {
      if (file.startsWith(e.key)) {
        final path = e.value + file.substring(e.key.length);
        return _extraFiles.contains(path) ? path : null;
      }
    }
    // the extra files first: sub/fixture.dart is its own file, not fixture.dart
    for (final f in _extraFiles) {
      if (file.endsWith('/$f')) return f;
    }
    if (file.endsWith('/$_fixtureFile')) return _fixtureFile;
    return null;
  }

  bool get inFixture => rel != null;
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

final _noPosRe = RegExp(r'^#\d+\s+(.*?)\s+\((.*)\)\s*$');

/// Frames of the trace with the ones that carry no position kept (line 0): the frame of
/// a `late` accessor calling its initializer has none.
List<_Frame> _parseAll(String trace) {
  final out = <_Frame>[];
  for (final l in trace.split('\n')) {
    final m = _frameRe.firstMatch(l);
    if (m != null) {
      out.add(_Frame(m[1]!, m[2]!, int.parse(m[3]!), int.parse(m[4]!)));
    } else if (_noPosRe.firstMatch(l) case final n?) {
      out.add(_Frame(n[1]!, n[2]!, 0, 0));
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
/// frame above it, with via "std", or "dep" (the hosted dependency called the callee). The frames below it are VM internals: the
/// harness takes via_entry from the source, never from them (§2.3). With no fixture frame at all (the driver
/// calls the entry) the call is recorded with file "" and line/col 0. Such a call that is not the driver's own (std
/// ran the callee from the event loop) makes [checkLate] fail.
/// It opens an activation and returns its number, which the function passes to [pe] when
/// it exits (the generator wraps the body in try/catch/finally, §2.4); it is -1 when the
/// run has ended.
int p(String callee) {
  final trace = StackTrace.current.toString();
  final all = _parseAll(trace);
  // all[1] is the callee: what is below it says who called. Checked before the run's end, so that a timer that fires late is named too.
  final below = all.skip(2);
  if (below.isNotEmpty && !below.first.file.startsWith(_rtPrefix) && !below.any((f) => f.inFixture) && !_claimed.contains(callee)) {
    _fromLoop.add(callee);
  }
  final run = _current('p($callee)');
  if (run == null) return -1;
  final fr = _parse(trace);
  final c = <String, Object>{'callee': callee, 'file': '', 'line': 0, 'col': 0};
  if (all.length > 3 && all[2].inFixture && all[2].line > 0 && all[3].inFixture && all[3].line == 0) {
    // The callee runs in a lazy initializer (`late`, top-level or static): the frames are the callee, the initializer
    // (at its expression: its line is the stmt), the accessor (no position) and the
    // reader. A local `late` has no accessor of its own: the frame after the initializer
    // is the reading function, again without a position, so the read is unknown and the
    // site stays line 0 (the harness rejects it, §2.3).
    c['file'] = all[2].rel!;
    c['stmt'] = all[2].line;
    if (!all[2].name.contains('#')) {
      for (var i = 4; i < all.length; i++) {
        if (all[i].inFixture && all[i].line > 0) {
          c['line'] = all[i].line;
          c['col'] = all[i].col;
          break;
        }
      }
    }
  } else if (all.length > 2 && all[1].name.startsWith('new ') && all[2].inFixture && all[2].line == 0 && all[2].name.startsWith('new ')) {
    // A constructor called by another constructor that has no position of its own: the implicit `super()` (a written
    // constructor without `super(...)`, or the default constructor). The stack only names the subclass constructor, so
    // the harness restores its position from the source (§2.3 `super-ctor`).
    c['file'] = all[2].rel!;
    c['ctor'] = normalize(all[2].name);
  } else if (fr.length > 2 && fr[2].inFixture) {
    c['file'] = fr[2].rel!;
    c['line'] = fr[2].line;
    c['col'] = fr[2].col;
  } else {
    for (var i = 3; i < fr.length; i++) {
      if (fr[i].inFixture) {
        c['file'] = fr[i].rel!;
        c['line'] = fr[i].line;
        c['col'] = fr[i].col;
        // 'dep' when the frame just above the callee is in the hosted dependency of the hostdep axis: it called the callee itself.
        c['via'] = fr[2].file.startsWith(_depPrefix) ? 'dep' : 'std';
        break;
      }
    }
  }
  if (run.callSet.add(jsonEncode(c))) run.calls.add(c);
  final n = run.open[callee] ?? 0;
  run.open[callee] = n + 1;
  run.acts.add({'callee': callee, 'entry': run.marks.length, 'end': '', if (n > 0) 'nested': true});
  return run.acts.length - 1;
}

/// Closes activation [a] with [end] ('return' or 'throw'). The first end wins: the catch
/// clause of a body says 'throw' before its finally clause says 'return'.
void pe(int a, String end) {
  final run = _current('pe($a)');
  if (run == null || a < 0 || run.acts[a]['end'] != '') return;
  run.acts[a]['end'] = end;
  final callee = run.acts[a]['callee'] as String;
  run.open[callee] = run.open[callee]! - 1;
}

/// The body of a function written with `=>`: runs [f] as activation [a] and closes it.
T px<T>(int a, T Function() f) {
  try {
    final r = f();
    pe(a, 'return');
    return r;
  } catch (_) {
    pe(a, 'throw');
    rethrow;
  }
}

/// One execution: marks, calls, end and the sequence really answered. A record
/// that arrives after the run ended is not added to anything; [checkLate] fails on it.
Future<Map<String, Object>> runSeq(List<bool> prefix, FutureOr<void> Function() f) async {
  final run = _Run(++_runIds, prefix);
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
  }, (e, s) {
    if (run.ended) {
      _late.add('uncaught error after run ${run.id} ended: $e');
    } else {
      finish('throw');
    }
  }, zoneValues: {#rivusBenchRun: run});
  final end = await done.future;
  run.ended = true;
  if (run.count > maxD) {
    throw StateError('rt: ${run.count} d() calls in one run (limit $maxD)');
  }
  for (final a in run.acts) {
    if (a['end'] == '') throw StateError('rt: the activation of ${a['callee']} did not end before the run did');
  }
  final answered = List<bool>.generate(run.count, (i) => i < prefix.length ? prefix[i] : false);
  return {'acts': run.acts, 'answered': answered, 'calls': run.calls, 'end': end, 'lines': run.lines, 'marks': run.marks, 'sinks': run.sinks, if (run.stringSinks.isNotEmpty) 'stringSinks': run.stringSinks};
}

/// Fails if std ran a function of the fixture from the event loop, or if something was recorded after its run ended. It lets the event loop
/// turn once first, so that zero-delay timers of the last run have fired.
Future<void> checkLate() async {
  await Future<void>.delayed(Duration.zero);
  if (_fromLoop.isNotEmpty) {
    throw StateError('rt: no fixture frame below ${_fromLoop.join(', ')}, and the driver did not call it: '
        'std ran it from the event loop, so the call has no site');
  }
  if (_late.isNotEmpty) {
    throw StateError('rt: records arrived after their run ended (a future, timer or stream outlived '
        'the fixture; await it): ${_late.take(5).join('; ')}');
  }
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
  await checkLate();
  final again = await runSeq([], f);
  if (jsonEncode(runs[0]) != jsonEncode(again)) {
    throw StateError('rt: isolation check failed: the all-false run differs between first and last '
        '(state leaks between runs, in marks or calls; mark the fixture fresh_process)');
  }
  return runs;
}

/// The driver: explores, or runs one sequence given as `--seq 1,0,1`.
Future<void> runDriver(List<String> args, FutureOr<void> Function() entry,
    {String fixtureFile = 'fixture.dart', List<String> extraFiles = const [], Map<String, String> packageRoots = const {}, Map<String, FutureOr<void> Function()>? flows}) async {
  _fixtureFile = fixtureFile;
  _extraFiles = extraFiles;
  _packageRoots = packageRoots;
  final li = args.indexOf('--from-loop');
  if (li >= 0) _claimed = args[li + 1].split(',').toSet();
  try {
    final fi = args.indexOf('--flows');
    if (fi >= 0) {
      final strings = <String, Object>{};
      // "--flows 6:flow_x" is the fresh-process form (docs/SPEC.md §4): one source value and one variant. "--flows 1,2:ctrl_a,ctrl_b" runs
      // the listed variants only, with all the source values (the probe pass of the control rows).
      final spec = args[fi + 1].split(':');
      var variants = flows ?? {};
      if (spec.length == 2) {
        variants = {for (final e in variants.entries) if (spec[1].split(',').contains(e.key)) e.key: e.value};
      }
      // "--flow-calls" also prints the calls the probes saw in each variant's runs (the combos set).
      final calls = args.contains('--flow-calls') ? <String, Object>{} : null;
      final out = await runFlows(variants, parseSources(spec[0]), strings, calls);
      stdout.writeln(jsonEncode({'flows': out, if (strings.isNotEmpty) 'strings': strings, if (calls != null) 'calls': calls}));
      return;
    }
    var mode = 'explore';
    List<Map<String, Object>> runs;
    final i = args.indexOf('--seq');
    if (i >= 0) {
      mode = 'seq';
      runs = [await runSeq(parseSeq(i + 1 < args.length ? args[i + 1] : ''), entry)];
    } else {
      runs = await explore(entry);
    }
    await checkLate();
    stdout.writeln(jsonEncode({'mode': mode, 'runs': runs}));
  } catch (e) {
    stderr.writeln(e);
    exit(1);
  }
}

/// Parses the source values of "--flows": "-1,6,37".
List<int> parseSources(String s) => s.split(',').map(int.parse).toList();

/// The value-flow check (§4): every variant is explored once per source value; the
/// result is, per variant and source value, the sink traces of its runs (one list of
/// the values the sink received per run). Whether they differ is decided by the harness.
/// The traces of the string sinks (§4.3) of the variants that recorded any go into [strings], in the same shape.
Future<Map<String, Object>> runFlows(Map<String, FutureOr<void> Function()> variants, List<int> sources,
    [Map<String, Object>? strings, Map<String, Object>? calls]) async {
  final out = <String, Object>{};
  for (final name in variants.keys.toList()..sort()) {
    final per = <Object>[];
    final sper = <Object>[];
    var rec = false;
    final seen = <String>{};
    final log = <Object>[];
    for (final v in sources) {
      _sourceValue = v;
      final runs = await explore(variants[name]!);
      for (final r in runs) {
        for (final c in r['calls'] as List<Map<String, Object>>) {
          if (seen.add(jsonEncode(c))) log.add(c);
        }
      }
      per.add([for (final r in runs) r['sinks']!]);
      sper.add([for (final r in runs) r['stringSinks'] ?? <String>[]]);
      rec = rec || runs.any((r) => r['stringSinks'] != null);
    }
    out[name] = per;
    if (calls != null) calls[name] = log;
    if (rec && strings != null) strings[name] = sper;
  }
  return out;
}

int _sourceValue = -1;

/// The source of the value-flow variants (§4): the value the harness passes in with
/// "--flows" (-1 outside a flow check).
int source() => _sourceValue;

/// The sink of the value-flow variants: records what it receives in the run.
void sink(int v) => _current('sink')?.sinks.add(v);

/// The string form of [source] (docs/SPEC.md §4): "src" and the decimal of the source value
/// ("src-1" outside a flow check), so that it changes with it.
///
/// A source value of [probeBase] or more is a probe pass of the stdlib take (docs/SPEC.md §10): it returns the probe string
/// `probeStrings[value - probeBase]`. The list is the same in the Go and Rust runtimes (a test of harness/truth compares them).
String sourceString() {
  final i = _sourceValue - probeBase;
  if (i >= 0 && i < probeStrings.length) return probeStrings[i];
  final h = _sourceValue - htmlBase;
  return h >= 0 && h < htmlStrings.length ? htmlStrings[h] : 'src$_sourceValue';
}

/// The HTML pass of the stdlib take (docs/SPEC.md §10): a source value of [htmlBase] or more returns `htmlStrings[value - htmlBase]`, a source
/// string with the characters that HTML and XML escape. The list is the same in the Go and Rust runtimes (a test of harness/truth compares them).
const int htmlBase = 2000000;
const List<String> htmlStrings = ['<src7>&"\''];

const int probeBase = 1000000;
const List<String> probeStrings = ['12345', '-7', 'true', 'false', '', '{"a":1}', 'aGVsbG8=', '68656c6c6f', 'a%20b'];

/// The sink of the string variants: records the string in the run, apart from [sink], so the
/// int traces do not change. The run's map has "stringSinks" only if something was recorded.
void sinkString(String v) => _current('sinkString')?.stringSinks.add(v);
