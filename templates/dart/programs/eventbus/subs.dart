import 'types.dart';

/// Writes an audit row for each event it gets, unless the number of the event is above its cap.
class Auditor implements Subscriber {
  final Out out;
  final int cap;

  Auditor(this.out, this.cap) {
    {{probe}}
  }

  @override
  void handle(Event ev) {
    {{probe}}
    if (ev.n > cap) {
      out.{{layer "rej"}}reject(ev.topic);
      return;
    }
    out.{{layer "aud"}}audit(ev);
  }
}

/// Keeps the text of the last event it got.
class LastSeen implements Subscriber {
  String val = '';

  @override
  void handle(Event ev) {
    {{probe}}
    {{layer "lstore"}}val = ev.text;
  }

  /// The text of the last event, as a future.
  Future<String> result() async {
    {{probe}}
    return {{layer "lload"}}val;
  }
}

/// Hides a text: what it returns does not depend on the text, except that an empty one stays empty.
String redact(String s) {
  {{probe}}
  if (s == '') {
    return '';
  }
  return '***';
}

/// Gives the events to [seen] with the text hidden.
class Redactor {
  final LastSeen seen;

  Redactor(this.seen) {
    {{probe}}
  }

  void call(Event ev) {
    {{probe}}
    seen.handle(Event(ev.topic, ev.n, redact(ev.text)));
  }
}

/// Sends a metric line for each event.
class Counter {
  final Out out;

  Counter(this.out) {
    {{probe}}
  }

  void call(Event ev) {
    {{probe}}
    out.{{layer "met"}}publish('${ev.topic}:${ev.n}/${ev.text}');
  }
}

/// Sends a metric line with the hidden text of a note.
class NoteLine {
  final Out out;

  NoteLine(this.out) {
    {{probe}}
  }

  void call(Event ev) {
    {{probe}}
    out.publish('note:${redact(ev.text)}');
  }
}
