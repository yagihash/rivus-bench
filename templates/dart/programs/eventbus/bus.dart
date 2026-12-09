import 'dart:async';

import 'types.dart';

/// Makes a subscriber of a closure.
class Func implements Subscriber {
  final Fn f;

  Func(this.f) {
    {{probe}}
  }

  @override
  void handle(Event ev) {
    {{probe}}
    f{{layer "adapt"}}(ev);
  }
}

class Entry {
  final String topic;
  final Subscriber sub;

  Entry(this.topic, this.sub) {
    {{probe}}
  }
}

/// The bus holds its subscribers in a list, in the order they subscribed: an event goes to them in that order.
class Bus {
  final List<Entry> subs = [];

  /// Adds [s] to the subscribers of a topic.
  void subscribe(String topic, Subscriber s) {
    {{probe}}
    subs.add(Entry(topic, s));
  }

  /// Gives the event to each subscriber of its topic and returns how many there were.
  int dispatch(Event ev) {
    {{probe}}
    var n = 0;
    for (final e in subs) {
      if (e.topic == ev.topic) {
        e.sub.{{layer "deliver"}}handle(ev);
        n++;
      }
    }
    return n;
  }
}

/// The one producer: it adds the events one by one to the stream of [ctl] and closes it after the last.
void publish(StreamController<Event> ctl, List<Event> evs) {
  {{probe}}
  for (final ev in evs) {
    ctl.{{layer "send"}}add(ev);
  }
  ctl.close();
}

/// Takes the events from [s] in order until the producer closes it, and gives each to the bus; an event that no subscriber took goes
/// to [dead].
Future<void> drain(Bus b, Stream<Event> s, Out dead) async {
  {{probe}}
  await {{layer "recv"}}for (final ev in s) {
    final n = b.{{layer "route"}}dispatch(ev);
    if (n == 0) {
      dead.{{layer "dead"}}deadLetter(ev);
    }
  }
}
