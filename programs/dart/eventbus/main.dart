// An event bus of the programs: one producer adds events to a stream, the bus hands them to the subscribers of their topic, and the
// dead letters have their own writer.
import 'bus.dart';
import 'dart:async';
import 'effects.dart';
import 'subs.dart';
import 'types.dart';

/// The events of a day. Each has a source in its payload; the ghost one is for a topic that nobody subscribed to.
Event order() {
  
  return Event('order', source('s-amt'), '');
}

Event login() {
  
  return Event('login', 0, sourceString('s-user'));
}

Event note() {
  
  return Event('note', 0, sourceString('s-note'));
}

Event ghost() {
  
  return Event(sourceString('s-topic'), 0, '?');
}

/// Wires the subscribers, starts the drain of the stream, lets the producer add [evs], and waits. A second [LastSeen] listens to the
/// logins only and nobody reads it.
Future<void> run(List<Event> evs, int limit) async {
  
  final Effects e = Effects();
  final Bus b = Bus();
  final Auditor aud = Auditor(e, limit);
  final LastSeen seen = LastSeen();
  final LastSeen shadow = LastSeen();
  final Func count = Func(Counter(e).call);
  Subscriber noteSub = seen;
  if (d()) {
    noteSub = Func(Redactor(seen).call);
  }
  b.subscribe('order', aud);
  b.subscribe('order', count);
  b.subscribe('login', aud);
  b.subscribe('login', count);
  b.subscribe('login', shadow);
  b.subscribe('note', noteSub);
  b.subscribe('note', Func(NoteLine(e).call));
  final StreamController<Event> ctl = StreamController<Event>(sync: true);
  final Future<void> done = drain(b, ctl.stream, e);
  publish(ctl, evs);
  await done;
  await e.finish();
  final String last = await seen.result();
  final Future<String> f = Future<String>.value(last);
  await f.then(e.last);
}

/// busRun is a day with an order, a login, a note and a ghost event; the cap is out of reach.
Future<void> busRun() async {
  
  await run([order(), login(), note(), ghost()], 5000);
}

/// busCap is a day with two orders and a note, under a cap that is read.
Future<void> busCap() async {
  
  await run([order(), Event('order', 30, ''), note()], source('s-cap'));
}

/// busNote is a day with a login and a note that a later note replaces.
Future<void> busNote() async {
  
  await run([login(), note(), Event('note', 0, 'bye')], 5000);
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
